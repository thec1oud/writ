package signer

import (
	"bytes"
	"context"
	"crypto/rsa"
	"errors"
	"fmt"
	"net"
	"sync"
	"time"

	"github.com/hiddeco/sshsig"
	"golang.org/x/crypto/ssh"
	"golang.org/x/crypto/ssh/agent"
)

// Purpose is what a signature is made for. Each purpose signs in a namespace
// of its own, so that a signature made for one never verifies for another,
// nor as a git commit's signature (ADR 0061).
type Purpose struct{ name string }

var (
	// Approval signs approvals of plans (ADR 0046).
	Approval = Purpose{"approval"}
	// Authorship signs the authorship of plans (ADR 0046).
	Authorship = Purpose{"authorship"}
	// BreakGlass signs break-glass statements (ADR 0051).
	BreakGlass = Purpose{"break-glass"}
	// Event signs journal events, as the principal who recorded them
	// (ADR 0066).
	Event = Purpose{"event"}
	// Request signs requests to hosts (ADR 0064).
	Request = Purpose{"request"}
	// Result signs a host's records of the requests it verified, with the
	// host's own key (ADR 0065).
	Result = Purpose{"result"}
	// TrustRoot signs versions of a trust root, as one of its admins
	// (ADR 0062).
	TrustRoot = Purpose{"trust-root"}
)

// Namespace returns the SSH signature namespace the purpose signs in.
func (purpose Purpose) Namespace() string { return purpose.name + "@writ.thec1oud.uk" }

// String returns the purpose's name.
func (purpose Purpose) String() string { return purpose.name }

// named refuses the zero purpose, which names none.
func (purpose Purpose) named() error {
	if purpose.name == "" {
		return errors.New("no purpose given: a signature is made and verified for one")
	}
	return nil
}

// hash is the one hash writ makes and accepts, as ssh-keygen makes them.
const hash = sshsig.HashSHA512

// minimumRSABits is the smallest RSA key NIST SP 800-131A Rev. 2 allows for
// signing; OpenSSH allows 1024.
const minimumRSABits = 2048

// FIDO2 signature flags (CTAP2, as OpenSSH's sk-api.h names them).
const (
	flagUserPresence     = 0x01
	flagUserVerification = 0x04
)

// accepted holds the plain-key types OpenSSH 9.6 accepts by default, and
// whether each is a FIDO2 key, which is to say hardware-backed.
var accepted = map[string]bool{
	ssh.KeyAlgoED25519:    false,
	ssh.KeyAlgoECDSA256:   false,
	ssh.KeyAlgoECDSA384:   false,
	ssh.KeyAlgoECDSA521:   false,
	ssh.KeyAlgoRSA:        false,
	ssh.KeyAlgoSKED25519:  true,
	ssh.KeyAlgoSKECDSA256: true,
}

// rsaAlgorithms are the RSA signature algorithms accepted: SHA-2 only.
var rsaAlgorithms = map[string]bool{ssh.KeyAlgoRSASHA512: true, ssh.KeyAlgoRSASHA256: true}

// Fingerprint names a key as ssh-keygen -l does: SHA256: and its unpadded
// base64 digest.
func Fingerprint(key ssh.PublicKey) string { return ssh.FingerprintSHA256(key) }

// Accepted refuses a key whose kind writ does not accept: anything but the
// plain keys OpenSSH 9.6 accepts by default, and RSA keys under 2048 bits.
// Certificates are refused (ADR 0061).
func Accepted(key ssh.PublicKey) error {
	if key == nil {
		return errors.New("no key")
	}
	if _, known := accepted[key.Type()]; !known {
		return fmt.Errorf("a key of kind %q is not accepted", key.Type())
	}
	if key.Type() != ssh.KeyAlgoRSA {
		return nil
	}
	// An agent's keys carry only their wire form, so the size is read from it.
	parsed, err := ssh.ParsePublicKey(key.Marshal())
	if err != nil {
		return fmt.Errorf("an RSA key that does not parse is not accepted: %w", err)
	}
	crypto, ok := parsed.(ssh.CryptoPublicKey)
	if !ok {
		return errors.New("an RSA key whose size cannot be read is not accepted")
	}
	rsaKey, ok := crypto.CryptoPublicKey().(*rsa.PublicKey)
	if !ok {
		return errors.New("an RSA key whose size cannot be read is not accepted")
	}
	if bits := rsaKey.N.BitLen(); bits < minimumRSABits {
		return fmt.Errorf("an RSA key of %d bits is not accepted: at least %d are needed", bits, minimumRSABits)
	}
	return nil
}

// Verified is what a verified signature shows of its signer.
type Verified struct {
	// Key is the key that made the signature.
	Key ssh.PublicKey
	// Fingerprint names the key.
	Fingerprint string
	// Hardware is whether the key is a FIDO2 key, held by a security key. A
	// key in a TPM cannot be told apart from a software key (ADR 0051).
	Hardware bool
	// Presence is whether the person touched the security key.
	Presence bool
	// Verification is whether the person also gave the key its PIN.
	Verification bool
}

// Verify checks signature, an SSH signature in its binary form, over message
// for purpose, against the one of keys that made it, and reports who signed.
// It refuses a key writ does not accept, a hash other than sha512, an RSA
// signature made with SHA-1, and a FIDO2 signature without a touch.
func Verify(purpose Purpose, message, signature []byte, keys []ssh.PublicKey) (Verified, error) {
	if err := purpose.named(); err != nil {
		return Verified{}, err
	}
	parsed, err := sshsig.ParseSignature(signature)
	if err != nil {
		return Verified{}, fmt.Errorf("not an SSH signature: %w", err)
	}
	if err := Accepted(parsed.PublicKey); err != nil {
		return Verified{}, err
	}
	fingerprint := Fingerprint(parsed.PublicKey)
	var key ssh.PublicKey
	for _, candidate := range keys {
		if candidate != nil && bytes.Equal(candidate.Marshal(), parsed.PublicKey.Marshal()) {
			key = candidate
			break
		}
	}
	if key == nil {
		return Verified{}, fmt.Errorf("signed by %s, which is not a key given", fingerprint)
	}
	if parsed.Namespace != purpose.Namespace() {
		return Verified{}, fmt.Errorf("signed in the namespace %q, not as %s (%s)", parsed.Namespace, purpose, purpose.Namespace())
	}
	if parsed.HashAlgorithm != hash {
		return Verified{}, fmt.Errorf("hashed with %q, not %s", parsed.HashAlgorithm, hash)
	}
	if err := checkAlgorithm(key, parsed.Signature); err != nil {
		return Verified{}, err
	}
	if err := sshsig.Verify(bytes.NewReader(message), parsed, key, hash, purpose.Namespace()); err != nil {
		return Verified{}, fmt.Errorf("the signature by %s does not verify: %w", fingerprint, err)
	}
	verified := Verified{Key: key, Fingerprint: fingerprint, Hardware: accepted[key.Type()]}
	if verified.Hardware {
		var fields struct {
			Flags   byte
			Counter uint32
		}
		if err := ssh.Unmarshal(parsed.Signature.Rest, &fields); err != nil {
			return Verified{}, fmt.Errorf("the signature by %s holds no security key flags", fingerprint)
		}
		verified.Presence = fields.Flags&flagUserPresence != 0
		verified.Verification = fields.Flags&flagUserVerification != 0
		if !verified.Presence {
			// x/crypto refuses this already; it is checked here too, so
			// that it never rests on a dependency alone.
			return Verified{}, fmt.Errorf("the signature by %s was made without a touch", fingerprint)
		}
	}
	return verified, nil
}

// checkAlgorithm refuses a signature whose algorithm is not its key's own,
// and an RSA signature made with SHA-1.
func checkAlgorithm(key ssh.PublicKey, signature *ssh.Signature) error {
	if key.Type() == ssh.KeyAlgoRSA {
		if !rsaAlgorithms[signature.Format] {
			return fmt.Errorf("an RSA signature made as %q is not accepted", signature.Format)
		}
		return nil
	}
	if signature.Format != key.Type() {
		return fmt.Errorf("a signature made as %q does not belong to a key of kind %q", signature.Format, key.Type())
	}
	return nil
}

// Signer signs messages for a purpose, with one key.
type Signer interface {
	// PublicKey returns the key that signs.
	PublicKey() ssh.PublicKey
	// Sign returns an SSH signature over message for purpose, in its binary
	// form, verified before it is returned.
	Sign(ctx context.Context, purpose Purpose, message []byte) ([]byte, error)
}

// New returns a signer that signs with key, such as a host's own key
// (ADR 0037). It refuses a key writ does not accept.
func New(key ssh.Signer) (Signer, error) {
	if key == nil {
		return nil, errors.New("no key")
	}
	if err := Accepted(key.PublicKey()); err != nil {
		return nil, err
	}
	return keySigner{key: key}, nil
}

type keySigner struct{ key ssh.Signer }

func (signer keySigner) PublicKey() ssh.PublicKey { return signer.key.PublicKey() }

func (signer keySigner) Sign(ctx context.Context, purpose Purpose, message []byte) ([]byte, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	return sign(signer.key, purpose, message)
}

// sign makes the signature and verifies it, so that a key or an agent that
// signs wrongly, or a security key that signs without a touch, is caught
// before anything is sent.
func sign(key ssh.Signer, purpose Purpose, message []byte) ([]byte, error) {
	if err := purpose.named(); err != nil {
		return nil, err
	}
	signature, err := sshsig.Sign(bytes.NewReader(message), key, hash, purpose.Namespace())
	if err != nil {
		return nil, fmt.Errorf("signing with %s: %w", Fingerprint(key.PublicKey()), err)
	}
	encoded := signature.Marshal()
	if _, err := Verify(purpose, message, encoded, []ssh.PublicKey{key.PublicKey()}); err != nil {
		return nil, fmt.Errorf("the signature made does not verify: %w", err)
	}
	return encoded, nil
}

// FromAgent returns a signer that signs through the SSH agent on conn with
// the key it holds whose fingerprint is given, never any other. The agent
// holds the private key, so writ never reads one.
//
// Signing through an agent cannot be interrupted, so when its context is
// cancelled the signer stops waiting, closes nothing, and refuses to sign
// again: a late answer would leave the connection out of step.
func FromAgent(conn net.Conn, fingerprint string) (Signer, error) {
	client := agent.NewClient(conn)
	keys, err := client.Signers()
	if err != nil {
		return nil, fmt.Errorf("listing the agent's keys: %w", err)
	}
	for _, key := range keys {
		if Fingerprint(key.PublicKey()) != fingerprint {
			continue
		}
		if err := Accepted(key.PublicKey()); err != nil {
			return nil, err
		}
		return &agentSigner{conn: conn, key: key}, nil
	}
	return nil, fmt.Errorf("the agent holds no key %s", fingerprint)
}

type agentSigner struct {
	conn net.Conn
	key  ssh.Signer

	mutex  sync.Mutex
	broken bool
}

func (signer *agentSigner) PublicKey() ssh.PublicKey { return signer.key.PublicKey() }

func (signer *agentSigner) Sign(ctx context.Context, purpose Purpose, message []byte) ([]byte, error) {
	signer.mutex.Lock()
	defer signer.mutex.Unlock()
	if signer.broken {
		return nil, errors.New("this signer stopped waiting for its agent once, and cannot sign again")
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	stop := context.AfterFunc(ctx, func() {
		// An expired deadline makes the agent client's pending read return.
		_ = signer.conn.SetDeadline(time.Unix(1, 0))
	})
	signature, err := sign(signer.key, purpose, message)
	if !stop() {
		signer.broken = true
		return nil, ctx.Err()
	}
	return signature, err
}
