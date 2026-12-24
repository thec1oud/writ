package signer_test

import (
	"bytes"
	"context"
	"crypto"
	"crypto/ecdsa"
	"crypto/ed25519"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/sha512"
	"encoding/base64"
	"encoding/binary"
	"io"
	"math/big"
	"net"
	"testing"
	"time"

	"github.com/hiddeco/sshsig"
	"github.com/stretchr/testify/require"
	"golang.org/x/crypto/ssh"
	"golang.org/x/crypto/ssh/agent"

	"github.com/thec1oud/writ/internal/signer"
)

// securityKey is a FIDO2 key made in software: it signs as a security key
// does, with whatever flags it is given, so that touch and PIN can be tested
// without hardware.
type securityKey struct {
	public  ssh.PublicKey
	ed25519 ed25519.PrivateKey
	ecdsa   *ecdsa.PrivateKey
	flags   byte
}

const application = "ssh:"

const (
	touch       = 0x01
	touchAndPIN = 0x05
)

func newSecurityKey(t *testing.T, kind string, flags byte) *securityKey {
	t.Helper()
	key := &securityKey{flags: flags}
	var wire []byte
	switch kind {
	case ssh.KeyAlgoSKED25519:
		public, private, err := ed25519.GenerateKey(rand.Reader)
		require.NoError(t, err)
		key.ed25519 = private
		wire = ssh.Marshal(struct{ Kind, Key, Application string }{kind, string(public), application})
	case ssh.KeyAlgoSKECDSA256:
		private, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
		require.NoError(t, err)
		key.ecdsa = private
		point, err := private.PublicKey.Bytes()
		require.NoError(t, err)
		wire = ssh.Marshal(struct{ Kind, Curve, Key, Application string }{kind, "nistp256", string(point), application})
	default:
		t.Fatalf("no security key of kind %s", kind)
	}
	public, err := ssh.ParsePublicKey(wire)
	require.NoError(t, err)
	key.public = public
	return key
}

func (key *securityKey) PublicKey() ssh.PublicKey { return key.public }

// Sign signs as a FIDO2 authenticator does: over the application's digest,
// the flags, a counter and the message's digest.
func (key *securityKey) Sign(_ io.Reader, data []byte) (*ssh.Signature, error) {
	const counter = 7
	applicationDigest, dataDigest := sha256.Sum256([]byte(application)), sha256.Sum256(data)
	var signed bytes.Buffer
	signed.Write(applicationDigest[:])
	signed.WriteByte(key.flags)
	_ = binary.Write(&signed, binary.BigEndian, uint32(counter))
	signed.Write(dataDigest[:])
	rest := ssh.Marshal(struct {
		Flags   byte
		Counter uint32
	}{key.flags, counter})
	if key.ed25519 != nil {
		return &ssh.Signature{Format: ssh.KeyAlgoSKED25519, Blob: ed25519.Sign(key.ed25519, signed.Bytes()), Rest: rest}, nil
	}
	digest := sha256.Sum256(signed.Bytes())
	r, s, err := ecdsa.Sign(rand.Reader, key.ecdsa, digest[:])
	if err != nil {
		return nil, err
	}
	return &ssh.Signature{Format: ssh.KeyAlgoSKECDSA256, Blob: ssh.Marshal(struct{ R, S *big.Int }{r, s}), Rest: rest}, nil
}

func softwareKey(t *testing.T, private crypto.Signer) ssh.Signer {
	t.Helper()
	key, err := ssh.NewSignerFromSigner(private)
	require.NoError(t, err)
	return key
}

func ed25519Key(t *testing.T) ssh.Signer {
	t.Helper()
	_, private, err := ed25519.GenerateKey(rand.Reader)
	require.NoError(t, err)
	return softwareKey(t, private)
}

func ecdsaKey(t *testing.T, curve elliptic.Curve) ssh.Signer {
	t.Helper()
	private, err := ecdsa.GenerateKey(curve, rand.Reader)
	require.NoError(t, err)
	return softwareKey(t, private)
}

func rsaKey(t *testing.T, bits int) ssh.Signer {
	t.Helper()
	private, err := rsa.GenerateKey(rand.Reader, bits)
	require.NoError(t, err)
	return softwareKey(t, private)
}

func newSigner(t *testing.T, key ssh.Signer) signer.Signer {
	t.Helper()
	made, err := signer.New(key)
	require.NoError(t, err)
	return made
}

func sign(t *testing.T, key ssh.Signer, purpose signer.Purpose, message []byte) []byte {
	t.Helper()
	signature, err := newSigner(t, key).Sign(context.Background(), purpose, message)
	require.NoError(t, err)
	return signature
}

func keys(signers ...ssh.Signer) []ssh.PublicKey {
	public := make([]ssh.PublicKey, 0, len(signers))
	for _, key := range signers {
		public = append(public, key.PublicKey())
	}
	return public
}

// handMade returns an SSH signature over message in namespace, built by hand
// from a signature over its signed data, so that a test can make one writ
// would never make.
func handMade(t *testing.T, public ssh.PublicKey, namespace string, message []byte, signData func([]byte) *ssh.Signature) []byte {
	t.Helper()
	digest := sha512.Sum512(message)
	signed := append([]byte("SSHSIG"), ssh.Marshal(struct {
		Namespace, Reserved, Hash string
		Digest                    []byte
	}{namespace, "", "sha512", digest[:]})...)
	signature := sshsig.Signature{Version: 1, PublicKey: public, Namespace: namespace, HashAlgorithm: sshsig.HashSHA512, Signature: signData(signed)}
	return signature.Marshal()
}

func TestSigning(t *testing.T) {
	t.Run("a signature made with a key verifies against that key", func(t *testing.T) {
		// GIVEN a key foo of each kind
		for name, foo := range map[string]ssh.Signer{
			"ssh-ed25519":                         ed25519Key(t),
			"ecdsa-sha2-nistp256, as a TPM holds": ecdsaKey(t, elliptic.P256()),
			"ecdsa-sha2-nistp384":                 ecdsaKey(t, elliptic.P384()),
			"ecdsa-sha2-nistp521":                 ecdsaKey(t, elliptic.P521()),
			"RSA of 2048 bits":                    rsaKey(t, 2048),
			"sk-ssh-ed25519@openssh.com":          newSecurityKey(t, ssh.KeyAlgoSKED25519, touch),
			"sk-ecdsa-sha2-nistp256@openssh.com":  newSecurityKey(t, ssh.KeyAlgoSKECDSA256, touch),
		} {
			t.Run(name, func(t *testing.T) {
				// AND the message bar
				bar := []byte("bar")

				// WHEN bar is signed with foo as an approval
				signature, err := newSigner(t, foo).Sign(context.Background(), signer.Approval, bar)
				require.NoError(t, err)

				// THEN the signature verifies against foo's public key
				verified, err := signer.Verify(signer.Approval, bar, signature, keys(foo))
				require.NoError(t, err)
				require.Equal(t, foo.PublicKey().Marshal(), verified.Key.Marshal())
				// AND it is an SSH signature hashed with sha512, as ssh-keygen makes them
				parsed, err := sshsig.ParseSignature(signature)
				require.NoError(t, err)
				require.Equal(t, sshsig.HashSHA512, parsed.HashAlgorithm)
				require.Equal(t, "approval@writ.thec1oud.uk", parsed.Namespace)
				if foo.PublicKey().Type() == ssh.KeyAlgoRSA {
					require.Equal(t, ssh.KeyAlgoRSASHA512, parsed.Signature.Format)
				}
			})
		}
	})

	t.Run("a signature does not verify against another key", func(t *testing.T) {
		// GIVEN keys foo and bar
		foo, bar := ed25519Key(t), ed25519Key(t)
		// AND the message baz signed with foo
		baz := []byte("baz")
		signature := sign(t, foo, signer.Approval, baz)

		// WHEN the signature is verified against bar
		_, err := signer.Verify(signer.Approval, baz, signature, keys(bar))

		// THEN it is refused
		require.ErrorContains(t, err, signer.Fingerprint(foo.PublicKey()))
	})

	t.Run("a signature made for one purpose does not verify for another", func(t *testing.T) {
		// GIVEN a key foo
		foo := ed25519Key(t)
		// AND the message bar signed by foo as an approval
		bar := []byte("bar")
		signature := sign(t, foo, signer.Approval, bar)

		// WHEN the signature is verified as an authorship
		_, err := signer.Verify(signer.Authorship, bar, signature, keys(foo))

		// THEN it is refused, naming the purpose it was made for
		require.ErrorContains(t, err, `"approval@writ.thec1oud.uk"`)
	})

	t.Run("every purpose signs in a namespace of its own", func(t *testing.T) {
		// GIVEN the purposes approval, authorship, break-glass, event, request, result
		// and trust-root
		purposes := map[string]signer.Purpose{
			"approval": signer.Approval, "authorship": signer.Authorship, "break-glass": signer.BreakGlass,
			"event": signer.Event, "request": signer.Request, "result": signer.Result, "trust-root": signer.TrustRoot,
		}
		// AND a message foo signed for each
		key := ed25519Key(t)
		foo := []byte("foo")
		for madeFor, made := range purposes {
			signature := sign(t, key, made, foo)
			for checkedFor, checked := range purposes {
				t.Run(madeFor+" as "+checkedFor, func(t *testing.T) {
					// WHEN each signature is verified for each other purpose
					_, err := signer.Verify(checked, foo, signature, keys(key))

					// THEN it is refused
					if madeFor == checkedFor {
						require.NoError(t, err)
					} else {
						require.ErrorContains(t, err, `"`+madeFor+`@writ.thec1oud.uk"`)
					}
				})
			}
			// AND each purpose's namespace is <purpose>@writ.thec1oud.uk
			require.Equal(t, madeFor+"@writ.thec1oud.uk", made.Namespace())
			require.Equal(t, madeFor, made.String())
		}
	})

	t.Run("nothing is signed or verified for no purpose", func(t *testing.T) {
		// GIVEN a key foo
		foo := ed25519Key(t)
		// AND the message bar
		bar := []byte("bar")
		// AND the zero purpose, which names no purpose
		var none signer.Purpose

		// WHEN bar is signed with foo for it
		_, signErr := newSigner(t, foo).Sign(context.Background(), none, bar)
		// AND a signature by foo over bar is verified for it
		outside, err := sshsig.Sign(bytes.NewReader(bar), foo, sshsig.HashSHA512, none.Namespace())
		require.NoError(t, err)
		_, verifyErr := signer.Verify(none, bar, outside.Marshal(), keys(foo))

		// THEN both are refused
		require.ErrorContains(t, signErr, "no purpose")
		require.ErrorContains(t, verifyErr, "no purpose")
	})

	t.Run("a signature over another message does not verify", func(t *testing.T) {
		// GIVEN a key foo
		foo := ed25519Key(t)
		// AND the messages bar and baz
		bar, baz := []byte("bar"), []byte("baz")
		// AND bar signed by foo
		signature := sign(t, foo, signer.Approval, bar)

		// WHEN the signature is verified for baz
		_, err := signer.Verify(signer.Approval, baz, signature, keys(foo))

		// THEN it is refused
		require.ErrorContains(t, err, "does not verify")
	})

	t.Run("a signature hashed with anything but sha512 is refused", func(t *testing.T) {
		// GIVEN a key foo
		foo := ed25519Key(t)
		// AND a signature by foo over the message bar, hashed with sha256
		bar := []byte("bar")
		signature, err := sshsig.Sign(bytes.NewReader(bar), foo, sshsig.HashSHA256, signer.Approval.Namespace())
		require.NoError(t, err)

		// WHEN it is verified against foo
		_, err = signer.Verify(signer.Approval, bar, signature.Marshal(), keys(foo))

		// THEN it is refused, naming the hash
		require.ErrorContains(t, err, `"sha256"`)
	})

	t.Run("a key of a kind writ does not accept cannot sign or be verified", func(t *testing.T) {
		authority, certified := ed25519Key(t), ed25519Key(t)
		certificate := &ssh.Certificate{Key: certified.PublicKey(), CertType: ssh.UserCert, ValidPrincipals: []string{"foo"}, ValidBefore: ssh.CertTimeInfinity}
		require.NoError(t, certificate.SignCert(rand.Reader, authority))
		// GIVEN a key foo, one case each
		for name, testCase := range map[string]struct {
			foo  func() ssh.Signer
			kind string
		}{
			"RSA of 1024 bits": {func() ssh.Signer { return rsaKey(t, 1024) }, "1024 bits"},
			"a certificate of an ed25519 key": {func() ssh.Signer {
				key, err := ssh.NewCertSigner(certificate, certified)
				require.NoError(t, err)
				return key
			}, ssh.CertAlgoED25519v01},
		} {
			t.Run(name, func(t *testing.T) {
				foo := testCase.foo()
				// AND a signature by foo made outside writ
				message := []byte("bar")
				outside, err := sshsig.Sign(bytes.NewReader(message), foo, sshsig.HashSHA512, signer.Approval.Namespace())
				require.NoError(t, err)

				// WHEN foo is used to sign
				_, signErr := signer.New(foo)
				// AND the signature is verified against foo
				_, verifyErr := signer.Verify(signer.Approval, message, outside.Marshal(), keys(foo))

				// THEN both are refused, naming the kind
				require.ErrorContains(t, signErr, testCase.kind)
				require.ErrorContains(t, verifyErr, testCase.kind)
			})
		}
	})

	t.Run("a signature whose algorithm is not its key's own is refused", func(t *testing.T) {
		// GIVEN a sk-ecdsa-sha2-nistp256 key foo
		foo := newSecurityKey(t, ssh.KeyAlgoSKECDSA256, touch)
		// AND a signature by foo made as webauthn-sk-ecdsa-sha2-nistp256@openssh.com
		message := []byte("bar")
		signature := handMade(t, foo.PublicKey(), signer.Approval.Namespace(), message, func(signed []byte) *ssh.Signature {
			made, err := foo.Sign(rand.Reader, signed)
			require.NoError(t, err)
			made.Format = "webauthn-sk-ecdsa-sha2-nistp256@openssh.com"
			return made
		})

		// WHEN it is verified against foo
		_, err := signer.Verify(signer.Approval, message, signature, keys(foo))

		// THEN it is refused, naming the algorithm
		require.ErrorContains(t, err, "webauthn-sk-ecdsa-sha2-nistp256@openssh.com")
	})

	t.Run("an RSA signature made with SHA-1 is refused", func(t *testing.T) {
		// GIVEN an RSA key foo of 2048 bits
		foo := rsaKey(t, 2048)
		// AND a signature by foo whose algorithm is ssh-rsa
		message := []byte("bar")
		signature := handMade(t, foo.PublicKey(), signer.Approval.Namespace(), message, func(signed []byte) *ssh.Signature {
			made, err := foo.(ssh.AlgorithmSigner).SignWithAlgorithm(rand.Reader, signed, ssh.KeyAlgoRSA)
			require.NoError(t, err)
			require.Equal(t, ssh.KeyAlgoRSA, made.Format)
			return made
		})

		// WHEN it is verified against foo
		_, err := signer.Verify(signer.Approval, message, signature, keys(foo))

		// THEN it is refused
		require.ErrorContains(t, err, `"ssh-rsa"`)
	})

	t.Run("a hardware-backed signature without user presence is refused", func(t *testing.T) {
		// GIVEN a sk-ssh-ed25519 key foo
		foo := newSecurityKey(t, ssh.KeyAlgoSKED25519, 0)
		// AND a signature by foo whose user-presence flag is not set
		message := []byte("bar")
		signature := handMade(t, foo.PublicKey(), signer.Approval.Namespace(), message, func(signed []byte) *ssh.Signature {
			made, err := foo.Sign(rand.Reader, signed)
			require.NoError(t, err)
			return made
		})

		// WHEN it is verified
		_, err := signer.Verify(signer.Approval, message, signature, keys(foo))

		// THEN it is refused
		require.ErrorContains(t, err, "presence")
	})

	t.Run("a signature that does not verify is never returned", func(t *testing.T) {
		// GIVEN a sk-ssh-ed25519 key foo that signs without user presence
		foo := newSecurityKey(t, ssh.KeyAlgoSKED25519, 0)
		// AND the message bar
		bar := []byte("bar")

		// WHEN bar is signed with foo
		signature, err := newSigner(t, foo).Sign(context.Background(), signer.Approval, bar)

		// THEN signing is refused
		require.ErrorContains(t, err, "does not verify")
		require.Nil(t, signature)
	})

	t.Run("a verified signature reports whether its key is hardware-backed", func(t *testing.T) {
		// GIVEN signatures by an ssh-ed25519 key foo
		// AND by an ecdsa-sha2-nistp256 key bar
		// AND by a sk-ssh-ed25519 key baz
		foo, bar, baz := ed25519Key(t), ecdsaKey(t, elliptic.P256()), newSecurityKey(t, ssh.KeyAlgoSKED25519, touch)
		message := []byte("qux")
		hardware := map[string]bool{}

		// WHEN all are verified
		for name, key := range map[string]ssh.Signer{"foo": foo, "bar": bar, "baz": baz} {
			verified, err := signer.Verify(signer.Approval, message, sign(t, key, signer.Approval, message), keys(foo, bar, baz))
			require.NoError(t, err)
			hardware[name] = verified.Hardware
		}

		// THEN foo's and bar's are reported as software
		// AND baz's as hardware-backed
		require.Equal(t, map[string]bool{"foo": false, "bar": false, "baz": true}, hardware)
	})

	t.Run("a signer is named by its key's fingerprint", func(t *testing.T) {
		// GIVEN a key foo whose SHA-256 fingerprint is computed in the test
		foo := ed25519Key(t)
		digest := sha256.Sum256(foo.PublicKey().Marshal())
		fingerprint := "SHA256:" + base64.RawStdEncoding.EncodeToString(digest[:])
		message := []byte("bar")

		// WHEN a signature by foo is verified
		verified, err := signer.Verify(signer.Approval, message, sign(t, foo, signer.Approval, message), keys(foo))

		// THEN the signer is reported as that fingerprint
		require.NoError(t, err)
		require.Equal(t, fingerprint, verified.Fingerprint)
		require.Equal(t, fingerprint, signer.Fingerprint(foo.PublicKey()))
	})
}

func TestUserVerification(t *testing.T) {
	t.Run("a verified FIDO2 signature reports whether the person gave a touch and a PIN", func(t *testing.T) {
		// GIVEN a sk-ssh-ed25519 key foo
		// AND signatures by foo, one case each
		message := []byte("bar")
		for name, testCase := range map[string]struct {
			flags        byte
			verification bool
		}{
			"with a touch and a PIN": {touchAndPIN, true},
			"with a touch only":      {touch, false},
		} {
			t.Run(name, func(t *testing.T) {
				foo := newSecurityKey(t, ssh.KeyAlgoSKED25519, testCase.flags)

				// WHEN each is verified
				verified, err := signer.Verify(signer.Approval, message, sign(t, foo, signer.Approval, message), keys(foo))

				// THEN user verification is reported for the first only
				// AND user presence for both
				require.NoError(t, err)
				require.Equal(t, testCase.verification, verified.Verification)
				require.True(t, verified.Presence)
			})
		}
	})
}

// serve runs keyring as an SSH agent and returns a connection to it.
func serve(t *testing.T, keyring agent.Agent) net.Conn {
	t.Helper()
	client, server := net.Pipe()
	t.Cleanup(func() { _ = client.Close(); _ = server.Close() })
	go func() { _ = agent.ServeAgent(keyring, server) }()
	return client
}

func keyring(t *testing.T, private ...crypto.PrivateKey) agent.Agent {
	t.Helper()
	held := agent.NewKeyring()
	for _, key := range private {
		require.NoError(t, held.Add(agent.AddedKey{PrivateKey: key}))
	}
	return held
}

func ed25519Private(t *testing.T) ed25519.PrivateKey {
	t.Helper()
	_, private, err := ed25519.GenerateKey(rand.Reader)
	require.NoError(t, err)
	return private
}

func publicOf(t *testing.T, private ed25519.PrivateKey) ssh.PublicKey {
	t.Helper()
	public, err := ssh.NewPublicKey(private.Public())
	require.NoError(t, err)
	return public
}

// silentAgent answers everything but a request to sign, which it never
// answers until it is released.
type silentAgent struct {
	agent.Agent
	release chan struct{}
}

func (silent silentAgent) Sign(ssh.PublicKey, []byte) (*ssh.Signature, error) {
	<-silent.release
	return nil, io.EOF
}

func TestSigningThroughAnAgent(t *testing.T) {
	t.Run("an agent signs with the key named by its fingerprint", func(t *testing.T) {
		// GIVEN an agent holding the keys foo and bar, bar an RSA key
		foo := ed25519Private(t)
		bar, err := rsa.GenerateKey(rand.Reader, 2048)
		require.NoError(t, err)
		barPublic, err := ssh.NewPublicKey(&bar.PublicKey)
		require.NoError(t, err)
		conn := serve(t, keyring(t, foo, bar))
		// AND the message baz
		baz := []byte("baz")

		// WHEN baz is signed through the agent with bar's fingerprint
		through, err := signer.FromAgent(conn, signer.Fingerprint(barPublic))
		require.NoError(t, err)
		signature, err := through.Sign(context.Background(), signer.Approval, baz)
		require.NoError(t, err)

		// THEN the signature verifies against bar
		_, err = signer.Verify(signer.Approval, baz, signature, []ssh.PublicKey{barPublic})
		require.NoError(t, err)
		parsed, err := sshsig.ParseSignature(signature)
		require.NoError(t, err)
		require.Equal(t, ssh.KeyAlgoRSASHA512, parsed.Signature.Format)
		// AND not against foo
		_, err = signer.Verify(signer.Approval, baz, signature, []ssh.PublicKey{publicOf(t, foo)})
		require.Error(t, err)
	})

	t.Run("a key the agent does not hold cannot be named", func(t *testing.T) {
		// GIVEN an agent holding the key foo
		conn := serve(t, keyring(t, ed25519Private(t)))
		// AND a key bar it does not hold
		bar := signer.Fingerprint(publicOf(t, ed25519Private(t)))

		// WHEN a signer is asked of the agent for bar's fingerprint
		_, err := signer.FromAgent(conn, bar)

		// THEN it is refused, naming bar's fingerprint
		require.ErrorContains(t, err, bar)
	})

	t.Run("signing through an agent stops when its context is cancelled", func(t *testing.T) {
		// GIVEN an agent foo that never answers a request to sign
		private := ed25519Private(t)
		release := make(chan struct{})
		t.Cleanup(func() { close(release) })
		conn := serve(t, silentAgent{Agent: keyring(t, private), release: release})
		through, err := signer.FromAgent(conn, signer.Fingerprint(publicOf(t, private)))
		require.NoError(t, err)
		// AND the message bar
		bar := []byte("bar")

		// WHEN signing bar through foo is cancelled
		ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
		defer cancel()
		_, err = through.Sign(ctx, signer.Approval, bar)

		// THEN signing returns the cancellation
		require.ErrorIs(t, err, context.DeadlineExceeded)
		// AND the signer refuses to sign again
		_, err = through.Sign(context.Background(), signer.Approval, bar)
		require.ErrorContains(t, err, "cannot sign again")
	})
}
