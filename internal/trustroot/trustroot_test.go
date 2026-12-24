package trustroot_test

import (
	"context"
	"slices"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/thec1oud/writ/internal/action"
	"github.com/thec1oud/writ/internal/plan"
	"github.com/thec1oud/writ/internal/policy"
	"github.com/thec1oud/writ/internal/signer"
	"github.com/thec1oud/writ/internal/trustroot"
	"github.com/thec1oud/writ/internal/trustroot/trustroottest"
)

func TestLoading(t *testing.T) {
	t.Run("a document that breaks the fixed schema is refused", func(t *testing.T) {
		// GIVEN each trust root foo, one case each:
		cases := map[string]struct {
			document func(t *testing.T, made *trustroottest.World) []byte
			refusal  string
		}{
			"an unknown field bar": {func(t *testing.T, made *trustroottest.World) []byte {
				return made.Edited(t, func(document map[string]any) { document["bar"] = 1 })
			}, "not a member of the trust root format"},
			"a threshold of zero": {func(t *testing.T, made *trustroottest.World) []byte {
				made.Document.Admins.Threshold = 0
				return made.Bytes(t)
			}, "a threshold is from 1"},
			"a threshold higher than the number of admins": {func(t *testing.T, made *trustroottest.World) []byte {
				made.Document.Admins.Threshold = 4
				return made.Bytes(t)
			}, "a threshold is from 1 to the number of admins, 3"},
			"an identity whose kind is not person, ci or agent": {func(t *testing.T, made *trustroottest.World) []byte {
				made.AddIdentity(t, "bar", "robot")
				return made.Bytes(t)
			}, "a kind is person, ci or agent"},
			"no expiry": {func(t *testing.T, made *trustroottest.World) []byte {
				return made.Edited(t, func(document map[string]any) { delete(document, "expires") })
			}, "every version expires"},
			"an environment with no tier": {func(t *testing.T, made *trustroottest.World) []byte {
				return made.Edited(t, func(document map[string]any) {
					delete(document["environments"].(map[string]any)["xyzzy"].(map[string]any), "tier")
				})
			}, "every environment has a tier"},
			"an environment whose tier is not one of the six": {func(t *testing.T, made *trustroottest.World) []byte {
				environment := made.Document.Environments["xyzzy"]
				environment.Tier = "prod"
				made.Document.Environments["xyzzy"] = environment
				return made.Bytes(t)
			}, "every environment has a tier"},
			"a production artifact whose rule asks for a key or digest alone": {func(t *testing.T, made *trustroottest.World) []byte {
				environment := made.Document.Environments["xyzzy"]
				environment.Tier = trustroot.Production
				made.Document.Environments["xyzzy"] = environment
				return made.Bytes(t)
			}, "a key or a digest alone is never enough"},
			"a production rule naming a whole ref namespace": {func(t *testing.T, made *trustroottest.World) []byte {
				rule := trustroottest.SigstoreRule()
				rule.Refs = []string{"refs/heads/"}
				made.Document.Release = trustroot.Rule{Sigstore: rule}
				return made.Bytes(t)
			}, "never a whole namespace"},
			"a rule naming a Sigstore trusted root the document does not pin": {func(t *testing.T, made *trustroottest.World) []byte {
				rule := trustroottest.SigstoreRule()
				rule.Instance = "bar"
				made.Document.Release = trustroot.Rule{Sigstore: rule}
				return made.Bytes(t)
			}, `"bar" is not a Sigstore trusted root the trust root holds`},
			"a host without a pinned SSH host key": {func(t *testing.T, made *trustroottest.World) []byte {
				host := made.Document.Hosts["plugh"]
				host.SSHHostKey = ""
				made.Document.Hosts["plugh"] = host
				return made.Bytes(t)
			}, "hosts.plugh.ssh_host_key"},
			"a host without a deploy user": {func(t *testing.T, made *trustroottest.World) []byte {
				host := made.Document.Hosts["plugh"]
				host.DeployUser = ""
				made.Document.Hosts["plugh"] = host
				return made.Bytes(t)
			}, "every host has a deploy user"},
			"a tier with no longest plan lifetime": {func(t *testing.T, made *trustroottest.World) []byte {
				delete(made.Document.Tiers, trustroot.Staging)
				return made.Bytes(t)
			}, "tiers.staging: every tier has a longest plan lifetime"},
			"an environment allowing an access profile the document does not define": {func(t *testing.T, made *trustroottest.World) []byte {
				environment := made.Document.Environments["xyzzy"]
				environment.Profiles = []string{"bar", "thud"}
				made.Document.Environments["xyzzy"] = environment
				return made.Bytes(t)
			}, `"bar" is not a profile the trust root defines`},
			"an access profile named builtin": {func(t *testing.T, made *trustroottest.World) []byte {
				made.Document.Profiles["builtin"] = trustroot.Profile{Write: []string{}, Network: trustroot.NetworkNone}
				return made.Bytes(t)
			}, "no profile of a trust root takes its name"},
			"a document not in canonical form": {func(t *testing.T, made *trustroottest.World) []byte {
				return append([]byte(" "), made.Bytes(t)...)
			}, "not in canonical form"},
			"a format other than 1": {func(t *testing.T, made *trustroottest.World) []byte {
				made.Document.Format = 2
				return made.Bytes(t)
			}, "this writ reads trust root format 1"},
			"a key written with a comment": {func(t *testing.T, made *trustroottest.World) []byte {
				made.Document.Identities["fred"].Keys[0].Key += " fred@example.invalid"
				return made.Bytes(t)
			}, "no options or comment"},
			"a key of a type writ does not accept": {func(t *testing.T, made *trustroottest.World) []byte {
				host := made.Document.Hosts["plugh"]
				host.Key = trustroottest.RSA1024Line(t)
				made.Document.Hosts["plugh"] = host
				return made.Bytes(t)
			}, "2048"},
			"a key stored as fido2 whose type is not a FIDO2 type": {func(t *testing.T, made *trustroottest.World) []byte {
				made.Document.Identities["fred"].Keys[0].Storage = trustroot.FIDO2
				return made.Bytes(t)
			}, "only a FIDO2 key type is stored as fido2"},
			"a FIDO2 key stored as software": {func(t *testing.T, made *trustroottest.World) []byte {
				made.AddPerson(t, "bar")
				made.Document.Identities["bar"].Keys[0] = trustroot.Key{Key: trustroottest.SecurityKeyLine(t), Storage: trustroot.Software}
				return made.Bytes(t)
			}, "a FIDO2 key's storage is fido2"},
			"one key held by two identities": {func(t *testing.T, made *trustroottest.World) []byte {
				made.AddPerson(t, "bar")
				made.Document.Identities["bar"].Keys[0] = made.Document.Identities["fred"].Keys[0]
				return made.Bytes(t)
			}, "already held"},
			"one key held by an identity and a host": {func(t *testing.T, made *trustroottest.World) []byte {
				host := made.Document.Hosts["plugh"]
				host.Key = made.Keys["fred"].Line
				made.Document.Hosts["plugh"] = host
				return made.Bytes(t)
			}, "already held"},
			"an admin who is not a person": {func(t *testing.T, made *trustroottest.World) []byte {
				made.AddIdentity(t, "bar", trustroot.CI)
				made.SetAdmins(2, "bar", "fred", "garply", "waldo")
				return made.Bytes(t)
			}, `the admin "bar" is not a person`},
			"solo: true in an environment whose tier is not production": {func(t *testing.T, made *trustroottest.World) []byte {
				environment := made.Document.Environments["xyzzy"]
				environment.Solo = true
				made.Document.Environments["xyzzy"] = environment
				return made.Bytes(t)
			}, "solo applies to production only"},
			"an environment naming a host the document does not hold": {func(t *testing.T, made *trustroottest.World) []byte {
				environment := made.Document.Environments["xyzzy"]
				environment.Hosts = []string{"bar", "plugh"}
				made.Document.Environments["xyzzy"] = environment
				return made.Bytes(t)
			}, `"bar" is not a host of the trust root`},
			"a list of names out of order": {func(t *testing.T, made *trustroottest.World) []byte {
				made.Document.Admins.Identities = []string{"waldo", "fred", "garply"}
				return made.Bytes(t)
			}, "out of order, or repeated"},
			"a list holding a name twice": {func(t *testing.T, made *trustroottest.World) []byte {
				made.Document.Admins.Identities = []string{"fred", "fred", "garply", "waldo"}
				return made.Bytes(t)
			}, "out of order, or repeated"},
		}
		for name, testCase := range cases {
			t.Run(name, func(t *testing.T) {
				made := trustroottest.NewWorld(t)
				foo := trustroottest.Seal(t, testCase.document(t, made), made.KeysOf("fred", "garply")...)

				// WHEN foo is loaded
				_, err := trustroot.Load(foo)

				// THEN it is refused, naming the reason
				require.ErrorContains(t, err, testCase.refusal)
			})
		}
	})

	t.Run("a version is loaded only when a threshold of its own admins signed it", func(t *testing.T) {
		// GIVEN a trust root foo with admins bar, baz and qux and a threshold of two
		made := trustroottest.NewWorld(t)
		made.AddPerson(t, "bar")
		made.AddPerson(t, "baz")
		made.AddPerson(t, "qux")
		quux := made.AddPerson(t, "quux")
		made.SetAdmins(2, "bar", "baz", "qux")
		second := trustroottest.NewKey(t)
		keys := []trustroot.Key{
			{Key: made.Keys["bar"].Line, Storage: trustroot.Software},
			{Key: second.Line, Storage: trustroot.Software},
		}
		if keys[1].Key < keys[0].Key {
			keys[0], keys[1] = keys[1], keys[0]
		}
		bar := made.Document.Identities["bar"]
		bar.Keys = keys
		made.Document.Identities["bar"] = bar
		foo := made.Bytes(t)
		// AND foo signed, one case each:
		for name, testCase := range map[string]struct {
			envelope []byte
			loaded   bool
		}{
			"by bar and baz":                    {trustroottest.Seal(t, foo, made.KeysOf("bar", "baz")...), true},
			"by bar alone":                      {trustroottest.Seal(t, foo, made.KeysOf("bar")...), false},
			"by bar with two of bar's keys":     {trustroottest.Seal(t, foo, made.Keys["bar"], second), false},
			"by bar and by quux, not an admin":  {trustroottest.Seal(t, foo, made.Keys["bar"], quux), false},
			"by bar, and by baz as an approval": {trustroottest.WithSignature(t, trustroottest.Seal(t, foo, made.Keys["bar"]), made.Keys["baz"], signer.Approval), false},
		} {
			t.Run(name, func(t *testing.T) {
				// WHEN foo is loaded
				_, err := trustroot.Load(testCase.envelope)

				// THEN only the first is loaded
				if testCase.loaded {
					require.NoError(t, err)
					return
				}
				// AND each other is refused, naming the threshold and the admins that counted
				require.ErrorContains(t, err, `signed by 1 of its own admins ("bar"); the threshold is 2`)
			})
		}
	})

	t.Run("a policy that breaks writ's Cedar schema, or names what the trust root does not hold, is refused", func(t *testing.T) {
		// GIVEN a trust root foo with a policy bar, one case each:
		for name, testCase := range map[string]struct {
			policy  string
			refusal string
		}{
			"that is not Cedar": {`permit (principal, action, resource`, "not Cedar"},
			"that holds two policies": {`permit (principal, action == Writ::Action::"inspect", resource);
permit (principal, action == Writ::Action::"plan", resource);`, "holds 2 policies"},
			"naming an action writ does not have":                 {`permit (principal, action == Writ::Action::"deploy", resource);`, "breaks writ's Cedar schema"},
			"reading an attribute its resource does not have":     {`forbid (principal, action == Writ::Action::"freeze", resource) when { resource.kind == "exec" };`, "breaks writ's Cedar schema"},
			"naming the tier prod, which is not a tier":           {`forbid (principal, action, resource in Writ::Tier::"prod");`, `Writ::Tier::"prod"`},
			"naming the person baz, whom foo does not name":       {`permit (principal == Writ::Person::"baz", action == Writ::Action::"inspect", resource);`, `Writ::Person::"baz"`},
			"naming the environment qux, which foo does not name": {`permit (principal, action == Writ::Action::"inspect", resource == Writ::Environment::"qux");`, `Writ::Environment::"qux"`},
		} {
			t.Run(name, func(t *testing.T) {
				made := trustroottest.NewWorld(t)
				made.Document.Policies["bar"] = testCase.policy

				// WHEN foo is loaded
				_, err := trustroot.Load(made.SignedBy(t, "fred", "garply"))

				// THEN it is refused, naming bar and the reason
				require.ErrorContains(t, err, "policies.bar")
				require.ErrorContains(t, err, testCase.refusal)
			})
		}
	})

	t.Run("a trust root is named by the SHA-256 of its document", func(t *testing.T) {
		// GIVEN a trust root foo
		made := trustroottest.NewWorld(t)
		foo := made.SignedBy(t, "fred", "garply")
		// AND a copy of foo signed by one more admin
		copied := made.SignedBy(t, "fred", "garply", "waldo")

		// WHEN both are loaded
		first, second := trustroottest.Load(t, foo), trustroottest.Load(t, copied)

		// THEN their digests are equal, the SHA-256 of foo's document
		require.Equal(t, plan.DigestOf(made.Bytes(t)), first.Digest())
		require.Equal(t, first.Digest(), second.Digest())
	})
}

func TestTiers(t *testing.T) {
	t.Run("an environment's tier is the one the trust root states, never one inferred from its name", func(t *testing.T) {
		// GIVEN a trust root naming, one case each:
		//   an environment called production with the tier development,
		//   an environment called foo with the tier production
		made := trustroottest.NewWorld(t)
		made.Document.Environments["production"] = trustroot.Environment{
			Tier: trustroot.Development, Hosts: []string{}, Profiles: []string{}, Artifacts: map[string]trustroot.Rule{},
		}
		made.Document.Environments["foo"] = trustroot.Environment{
			Tier: trustroot.Production, Hosts: []string{}, Profiles: []string{}, Artifacts: map[string]trustroot.Rule{},
		}
		root := trustroottest.Load(t, made.SignedBy(t, "fred", "garply"))

		// WHEN each environment's tier is looked up
		production, err := root.Tier("production")
		require.NoError(t, err)
		foo, err := root.Tier("foo")
		require.NoError(t, err)

		// THEN it is the tier the trust root states
		require.Equal(t, trustroot.Development, production)
		require.Equal(t, trustroot.Production, foo)
	})
}

// chain makes versions 1 to n of a trust root, each signed by fred and
// garply, who stay its admins.
func chain(t *testing.T, made *trustroottest.World, n int) trustroottest.Versions {
	t.Helper()
	held := trustroottest.Versions{}
	for version := 1; version <= n; version++ {
		made.Document.Version = version
		held[version] = made.SignedBy(t, "fred", "garply")
	}
	return held
}

func TestPinning(t *testing.T) {
	t.Run("a chain is trusted only from its pinned version", func(t *testing.T) {
		// GIVEN versions 1 to 3 of a trust root in a store
		made := trustroottest.NewWorld(t)
		store := chain(t, made, 3)
		// AND version 1 pinned by its number and its digest
		pin := trustroot.Pin{Version: 1, Digest: trustroottest.Load(t, store[1]).Digest()}
		// AND, one case each:
		//   versions 2 and 3 properly signed (version 3 is trusted),
		//   version 2 replaced in the store by a version signed by other admins,
		//   version 1 in the store replaced, so it no longer matches the pin
		other := trustroottest.NewWorld(t)
		other.Document.Version = 2
		replacedFirst := trustroottest.NewWorld(t)
		for name, testCase := range map[string]struct {
			store   trustroottest.Versions
			refusal string
		}{
			"properly signed":       {store, ""},
			"version 2 replaced":    {trustroottest.Versions{1: store[1], 2: other.SignedBy(t, "fred", "garply"), 3: store[3]}, "trust root version 2"},
			"version 1 not the pin": {trustroottest.Versions{1: replacedFirst.SignedBy(t, "fred", "garply"), 2: store[2], 3: store[3]}, "trust root version 1"},
		} {
			t.Run(name, func(t *testing.T) {
				// WHEN the chain is walked from the pin
				root, err := trustroot.Walk(context.Background(), testCase.store, pin)

				// THEN only the first case yields version 3
				if testCase.refusal == "" {
					require.NoError(t, err)
					require.Equal(t, 3, root.Version())
					return
				}
				// AND each other names the version where the chain breaks
				require.ErrorContains(t, err, testCase.refusal)
			})
		}
	})
}

// rotation holds versions 1 and 2 of a trust root: version 1's admins are
// foo, bar and baz, and version 2's are given; both thresholds are two.
type rotation struct {
	first, second *trustroottest.World
}

func newRotation(t *testing.T, secondAdmins ...string) rotation {
	t.Helper()
	first := trustroottest.NewWorld(t)
	for _, admin := range []string{"foo", "bar", "baz", "qux", "quux"} {
		first.AddPerson(t, admin)
	}
	first.SetAdmins(2, "foo", "bar", "baz")
	second := &trustroottest.World{Document: first.Document, Keys: first.Keys}
	second.Document.Identities = map[string]trustroot.Identity{}
	for name, identity := range first.Document.Identities {
		identity.Keys = slices.Clone(identity.Keys)
		second.Document.Identities[name] = identity
	}
	second.Document.Version = 2
	second.Document.Admins = trustroot.Admins{}
	second.SetAdmins(2, secondAdmins...)
	return rotation{first: first, second: second}
}

func TestRotating(t *testing.T) {
	t.Run("a new version signed by a threshold of the old admins and of its own is accepted", func(t *testing.T) {
		// GIVEN a held trust root at version 1 with admins foo, bar and baz
		// and a threshold of two
		// AND version 2 with admins foo, bar and qux and a threshold of two,
		// signed by foo, bar and qux
		versions := newRotation(t, "foo", "bar", "qux")
		held := trustroottest.Load(t, versions.first.SignedBy(t, "foo", "bar"))
		offered := versions.second.SignedBy(t, "foo", "bar", "qux")

		// WHEN version 2 is offered
		next, err := held.Rotate(offered)

		// THEN it is accepted as the held version
		require.NoError(t, err)
		require.Equal(t, 2, next.Version())
	})

	t.Run("a new version short of either threshold is refused", func(t *testing.T) {
		// GIVEN a held version 1 with admins foo, bar and baz and a threshold of two
		// AND version 2 with admins foo, qux and quux and a threshold of two
		// AND version 2 signed in each way, one case each:
		for name, testCase := range map[string]struct {
			sign    func(t *testing.T, versions rotation) []byte
			revoke  bool
			refusal string
		}{
			"by foo alone": {func(t *testing.T, versions rotation) []byte {
				return versions.second.SignedBy(t, "foo")
			}, false, `signed by 1 of its own admins ("foo"); the threshold is 2`},
			"by foo twice, with two keys of one identity": {func(t *testing.T, versions rotation) []byte {
				extra := trustroottest.NewKey(t)
				for _, version := range []*trustroottest.World{versions.first, versions.second} {
					identity := version.Document.Identities["foo"]
					identity.Keys = sortedKeys(append([]trustroot.Key{{Key: extra.Line, Storage: trustroot.Software}}, identity.Keys...))
					version.Document.Identities["foo"] = identity
				}
				return trustroottest.Seal(t, versions.second.Bytes(t), versions.second.Keys["foo"], extra, versions.second.Keys["qux"])
			}, false, `signed by 1 of version 1's admins ("foo"); the threshold is 2`},
			"by foo and by qux, not one of version 1's admins": {func(t *testing.T, versions rotation) []byte {
				return versions.second.SignedBy(t, "foo", "qux")
			}, false, `signed by 1 of version 1's admins ("foo"); the threshold is 2`},
			"by foo and by bar, whose key version 1 revokes": {func(t *testing.T, versions rotation) []byte {
				return versions.second.SignedBy(t, "foo", "bar", "qux")
			}, true, "revoked, and not counted"},
			"by foo and bar only, none of version 2's other admins": {func(t *testing.T, versions rotation) []byte {
				return versions.second.SignedBy(t, "foo", "bar")
			}, false, `signed by 1 of its own admins ("foo"); the threshold is 2`},
		} {
			t.Run(name, func(t *testing.T) {
				versions := newRotation(t, "foo", "qux", "quux")
				offered := testCase.sign(t, versions)
				if testCase.revoke {
					versions.first.Document.Revocations = []trustroot.Revocation{{Key: versions.first.Keys["bar"].Line, Reason: "corge"}}
				}
				held := trustroottest.Load(t, versions.first.SignedBy(t, "foo", "baz"))

				// WHEN version 2 is offered
				_, err := held.Rotate(offered)

				// THEN it is refused, naming the threshold and the signatures that counted
				require.ErrorContains(t, err, testCase.refusal)
				// AND version 1 stays held
				require.Equal(t, 1, held.Version())
			})
		}
	})

	t.Run("only the next version, exactly, is accepted", func(t *testing.T) {
		// GIVEN a held version 2
		made := trustroottest.NewWorld(t)
		store := chain(t, made, 4)
		held := trustroottest.Load(t, store[2])
		// AND, properly signed, one case each:
		//   version 1,
		//   a version 2 with different content,
		//   version 4, skipping version 3
		made.Document.Version = 2
		made.Document.Expires = plan.Time{Time: trustroottest.Expires.Add(time.Hour)}
		for name, offered := range map[string][]byte{
			"version 1":                          store[1],
			"a version 2 with different content": made.SignedBy(t, "fred", "garply"),
			"version 4, skipping version 3":      store[4],
		} {
			t.Run(name, func(t *testing.T) {
				// WHEN it is offered
				_, err := held.Rotate(offered)

				// THEN it is refused, naming the version expected
				require.ErrorContains(t, err, "only version 3 replaces version 2")
				// AND version 2 stays held
				require.Equal(t, 2, held.Version())
			})
		}
	})

	t.Run("a revoked key never counts for a trust root's signatures", func(t *testing.T) {
		// GIVEN a held version 1 with admins foo, bar and baz and a threshold
		// of two, signed by foo and baz
		// AND version 1 revoking bar's key, one case each:
		//   outright,
		//   from a time qux, after which version 2 is offered
		qux := plan.Time{Time: trustroottest.Epoch}
		for name, from := range map[string]*plan.Time{"outright": nil, "from a time": &qux} {
			t.Run(name, func(t *testing.T) {
				versions := newRotation(t, "foo", "bar")
				// AND version 2, with admins foo and bar, signed by foo and bar
				offered := versions.second.SignedBy(t, "foo", "bar")
				versions.first.Document.Revocations = []trustroot.Revocation{{Key: versions.first.Keys["bar"].Line, Reason: "quux", From: from}}
				held := trustroottest.Load(t, versions.first.SignedBy(t, "foo", "baz"))

				// WHEN version 2 is offered
				_, err := held.Rotate(offered)

				// THEN it is refused, naming bar's revocation
				require.ErrorContains(t, err, `revoked, and not counted: "bar"'s key `+signer.Fingerprint(versions.first.Keys["bar"].Public))
			})
		}
	})

	t.Run("a holder that missed versions walks the chain one version at a time", func(t *testing.T) {
		// GIVEN a held version 1
		// AND versions 2, 3 and 4, versions 2 and 3 expired and version 4 not
		// AND, one case each:
		//   each version properly signed against the one before (version 4 is held),
		//   version 3 signed by admins version 2 does not name (version 2 is held)
		for name, broken := range map[string]bool{"properly signed": false, "version 3 signed by others": true} {
			t.Run(name, func(t *testing.T) {
				made := trustroottest.NewWorld(t)
				made.AddPerson(t, "foo")
				made.AddPerson(t, "bar")
				offered := map[int][]byte{}
				var first []byte
				for version := 1; version <= 4; version++ {
					made.Document.Version = version
					made.Document.Expires = plan.Time{Time: trustroottest.Epoch.Add(time.Duration(version) * time.Hour)}
					if version == 4 {
						made.Document.Expires = trustroottest.Expires
					}
					signers := []string{"fred", "garply"}
					if broken && version == 3 {
						made.SetAdmins(2, "bar", "foo")
						signers = []string{"bar", "foo"}
					}
					envelope := made.SignedBy(t, signers...)
					if version == 1 {
						first = envelope
					} else {
						offered[version] = envelope
					}
				}
				held := trustroottest.Load(t, first)
				now := trustroottest.Epoch.Add(5 * time.Hour)

				// WHEN versions 2, 3 and 4 are offered in turn
				var refusal error
				for version := 2; version <= 4 && refusal == nil; version++ {
					next, err := held.Rotate(offered[version])
					if err != nil {
						refusal = err
						break
					}
					held = next
				}

				// THEN the held version is the one the case names
				if !broken {
					require.NoError(t, refusal)
					require.Equal(t, 4, held.Version())
					require.NoError(t, held.Expired(now))
					return
				}
				require.Equal(t, 2, held.Version())
				// AND in the second case the refusal names version 3
				require.ErrorContains(t, refusal, "version 3")
			})
		}
	})
}

func sortedKeys(keys []trustroot.Key) []trustroot.Key {
	for i := range keys {
		for j := i + 1; j < len(keys); j++ {
			if keys[j].Key < keys[i].Key {
				keys[i], keys[j] = keys[j], keys[i]
			}
		}
	}
	return keys
}

func TestExpiry(t *testing.T) {
	t.Run("an expired trust root allows nothing but its own replacement", func(t *testing.T) {
		// GIVEN a held trust root foo that expired at bar
		made := trustroottest.NewWorld(t)
		bar := trustroottest.Epoch.Add(time.Hour)
		made.Document.Expires = plan.Time{Time: bar}
		made.AddPerson(t, "baz")
		made.Document.Policies["qux"] = `permit (principal == Writ::Person::"baz", action, resource);`
		foo := trustroottest.Load(t, made.SignedBy(t, "fred", "garply"))
		// AND a clock reading after bar
		now := bar.Add(time.Second)
		stepped := &plan.Plan{Environment: "xyzzy", Steps: map[string]plan.Step{"quux": {Kind: plan.Exec, Profile: "thud"}}}

		// WHEN each action of the policy is asked for
		for _, verb := range action.All() {
			request := policy.Request{Principal: "baz", Action: verb, Environment: "xyzzy", Plan: stepped, Step: "quux", Approvals: policy.Count{People: 2, Others: 2}}
			if verb == action.ProposeTrustRoot {
				request.Environment = ""
			}
			_, err := policy.Authorise(foo, request, now)

			// THEN every action is refused, naming the expiry
			require.ErrorContains(t, err, "trust root version 1 expired at 2026-01-01T01:00:00Z", verb)
			var expired *trustroot.ExpiredError
			require.ErrorAs(t, err, &expired, verb)
		}
		require.Error(t, foo.Expired(now))
		// AND only offering a new trust root is allowed
		made.Document.Version = 2
		made.Document.Expires = trustroottest.Expires
		next, err := foo.Rotate(made.SignedBy(t, "fred", "garply"))
		require.NoError(t, err)
		require.NoError(t, next.Expired(now))
	})
}

func TestRevoking(t *testing.T) {
	t.Run("anything signed by a key revoked outright is refused", func(t *testing.T) {
		// GIVEN a trust root revoking the key foo outright
		made := trustroottest.NewWorld(t)
		foo := made.AddPerson(t, "foo")
		made.Document.Revocations = []trustroot.Revocation{{Key: foo.Line, Reason: "bar"}}
		root := trustroottest.Load(t, made.SignedBy(t, "fred", "garply"))
		// AND an approval signed by foo

		// WHEN the approval is checked
		_, err := root.Identify(foo.Public, trustroottest.Epoch)

		// THEN it is refused, naming foo's revocation
		require.ErrorContains(t, err, signer.Fingerprint(foo.Public)+" is revoked outright: bar")
	})

	t.Run("a key revoked from a time is refused for what the host first saw after that time", func(t *testing.T) {
		// GIVEN a trust root revoking the key foo from the time bar
		made := trustroottest.NewWorld(t)
		foo := made.AddPerson(t, "foo")
		bar := plan.Time{Time: trustroottest.Epoch.Add(time.Hour)}
		made.Document.Revocations = []trustroot.Revocation{{Key: foo.Line, Reason: "baz", From: &bar}}
		root := trustroottest.Load(t, made.SignedBy(t, "fred", "garply"))
		// AND an approval by foo that the host first recorded before bar
		before := bar.Add(-time.Second)
		// AND an approval by foo, stating a time before bar, first seen after bar
		after := bar.Add(time.Second)

		// WHEN both are checked
		first, firstErr := root.Identify(foo.Public, before)
		_, secondErr := root.Identify(foo.Public, after)

		// THEN the first is accepted
		require.NoError(t, firstErr)
		require.Equal(t, "foo", first.Name)
		// AND the second is refused, since the signer can state any time
		require.ErrorContains(t, secondErr, "is revoked from 2026-01-01T01:00:00Z")
	})
}

func TestRules(t *testing.T) {
	t.Run("an artifact's rule is looked up by environment and artifact, never by builder", func(t *testing.T) {
		// GIVEN a trust root giving the artifact foo the rule bar in environment
		// baz, and the rule qux in environment quux
		made := trustroottest.NewWorld(t)
		bar := trustroot.Rule{Digest: &trustroot.DigestRule{}}
		qux := trustroot.Rule{SSH: &trustroot.SSHRule{Keys: []string{trustroottest.NewKey(t).Line}, Namespace: "file"}}
		for environment, rule := range map[string]trustroot.Rule{"baz": bar, "quux": qux} {
			made.Document.Environments[environment] = trustroot.Environment{
				Tier: trustroot.Testing, Hosts: []string{}, Profiles: []string{}, Artifacts: map[string]trustroot.Rule{"foo": rule},
			}
		}
		root := trustroottest.Load(t, made.SignedBy(t, "fred", "garply"))

		// WHEN foo's rule is looked up for baz and for quux
		inBaz, err := root.Rule("baz", "foo")
		require.NoError(t, err)
		inQuux, err := root.Rule("quux", "foo")
		require.NoError(t, err)

		// THEN they are bar and qux
		require.Equal(t, bar, inBaz)
		require.Equal(t, qux, inQuux)
		// AND the lookup takes no builder
	})

	t.Run("an artifact with no rule in an environment is refused there", func(t *testing.T) {
		// GIVEN a trust root giving the artifact foo a rule in environment bar only
		// AND an environment baz that the trust root names
		made := trustroottest.NewWorld(t)
		for environment, artifacts := range map[string]map[string]trustroot.Rule{
			"bar": {"foo": {Digest: &trustroot.DigestRule{}}}, "baz": {},
		} {
			made.Document.Environments[environment] = trustroot.Environment{
				Tier: trustroot.Testing, Hosts: []string{}, Profiles: []string{}, Artifacts: artifacts,
			}
		}
		root := trustroottest.Load(t, made.SignedBy(t, "fred", "garply"))

		// WHEN foo's rule is looked up for baz
		_, err := root.Rule("baz", "foo")

		// THEN it is refused, naming foo and baz
		require.ErrorContains(t, err, `the artifact "foo" has no rule in the environment "baz"`)
	})
}

func TestHosts(t *testing.T) {
	t.Run("each host carries its pinned SSH host key and deploy user", func(t *testing.T) {
		// GIVEN a trust root naming the host foo with the SSH host key bar and the deploy user baz
		made := trustroottest.NewWorld(t)
		bar := trustroottest.NewKey(t).Line
		made.Document.Hosts["foo"] = trustroot.Host{Key: trustroottest.NewKey(t).Line, SSHHostKey: bar, DeployUser: "baz", Recipients: []string{}, Services: []string{}}
		root := trustroottest.Load(t, made.SignedBy(t, "fred", "garply"))

		// WHEN foo is looked up
		foo, err := root.Host("foo")
		require.NoError(t, err)

		// THEN its SSH host key is bar and its deploy user baz
		require.Equal(t, bar, foo.SSHHostKey)
		require.Equal(t, "baz", foo.DeployUser)
		// AND they change only through a rotation, like everything in the document
		foo.DeployUser = "qux"
		again, err := root.Host("foo")
		require.NoError(t, err)
		require.Equal(t, "baz", again.DeployUser)
	})
}

// breakGlass declares break-glass in the environment xyzzy, made production.
func breakGlass(t *testing.T, made *trustroottest.World, declaration *trustroot.BreakGlass) {
	t.Helper()
	environment := made.Document.Environments["xyzzy"]
	environment.Tier = trustroot.Production
	environment.Artifacts = map[string]trustroot.Rule{"thud": {Sigstore: trustroottest.SigstoreRule()}}
	environment.BreakGlass = declaration
	made.Document.Environments["xyzzy"] = environment
}

func TestBreakGlass(t *testing.T) {
	t.Run("break-glass is off in an environment that does not declare it", func(t *testing.T) {
		// GIVEN a trust root with the environment foo, which declares no break-glass
		made := trustroottest.NewWorld(t)
		made.Document.Environments["foo"] = trustroot.Environment{
			Tier: trustroot.Production, Hosts: []string{}, Profiles: []string{}, Artifacts: map[string]trustroot.Rule{},
		}
		root := trustroottest.Load(t, made.SignedBy(t, "fred", "garply"))

		// WHEN foo's break-glass keys are looked up
		keys := root.BreakGlassKeys("foo")

		// THEN there are none
		require.Empty(t, keys)
	})

	t.Run("a break-glass declaration that breaks its rules is refused", func(t *testing.T) {
		// GIVEN an environment foo declaring break-glass, one case each:
		for name, testCase := range map[string]struct {
			declare func(t *testing.T, made *trustroottest.World) *trustroot.BreakGlass
			refusal string
		}{
			"naming no key": {func(t *testing.T, made *trustroottest.World) *trustroot.BreakGlass {
				return &trustroot.BreakGlass{Keys: []trustroot.BreakGlassKey{}, PlanLifetime: plan.Duration(time.Hour)}
			}, "break-glass names at least one key"},
			"naming a key whose identity is not a person": {func(t *testing.T, made *trustroottest.World) *trustroot.BreakGlass {
				made.AddIdentity(t, "bar", trustroot.Agent)
				return &trustroot.BreakGlass{Keys: []trustroot.BreakGlassKey{{Key: trustroottest.SecurityKeyLine(t), Person: "bar", Storage: trustroot.FIDO2}}, PlanLifetime: plan.Duration(time.Hour)}
			}, `"bar" is not a person of the trust root`},
			"naming a key that also signs approvals, authorship or requests": {func(t *testing.T, made *trustroottest.World) *trustroot.BreakGlass {
				return &trustroot.BreakGlass{Keys: []trustroot.BreakGlassKey{{Key: made.Keys["fred"].Line, Person: "fred", Storage: trustroot.TPM}}, TPM: true, PlanLifetime: plan.Duration(time.Hour)}
			}, "already held by the identity fred"},
			"naming a TPM key without allowing TPM keys": {func(t *testing.T, made *trustroottest.World) *trustroot.BreakGlass {
				return &trustroot.BreakGlass{Keys: []trustroot.BreakGlassKey{{Key: trustroottest.NewKey(t).Line, Person: "fred", Storage: trustroot.TPM}}, PlanLifetime: plan.Duration(time.Hour)}
			}, "a TPM key breaks glass only where tpm is allowed"},
			"naming a software key": {func(t *testing.T, made *trustroottest.World) *trustroot.BreakGlass {
				return &trustroot.BreakGlass{Keys: []trustroot.BreakGlassKey{{Key: trustroottest.NewKey(t).Line, Person: "fred", Storage: trustroot.Software}}, TPM: true, PlanLifetime: plan.Duration(time.Hour)}
			}, `the storage "software" is not one of`},
			"with no longest plan lifetime": {func(t *testing.T, made *trustroottest.World) *trustroot.BreakGlass {
				return &trustroot.BreakGlass{Keys: []trustroot.BreakGlassKey{{Key: trustroottest.SecurityKeyLine(t), Person: "fred", Storage: trustroot.FIDO2}}}
			}, "break-glass has a longest plan lifetime"},
			"with a lifetime longer than foo's tier allows": {func(t *testing.T, made *trustroottest.World) *trustroot.BreakGlass {
				return &trustroot.BreakGlass{Keys: []trustroot.BreakGlassKey{{Key: trustroottest.SecurityKeyLine(t), Person: "fred", Storage: trustroot.FIDO2}}, PlanLifetime: plan.Duration(48 * time.Hour)}
			}, "longer than the tier production allows, 24h0m0s"},
		} {
			t.Run(name, func(t *testing.T) {
				made := trustroottest.NewWorld(t)
				breakGlass(t, made, testCase.declare(t, made))

				// WHEN the trust root is loaded
				_, err := trustroot.Load(made.SignedBy(t, "fred", "garply"))

				// THEN it is refused, naming foo and the reason
				require.ErrorContains(t, err, "environments.xyzzy.break_glass")
				require.ErrorContains(t, err, testCase.refusal)
			})
		}
	})

	t.Run("a TPM key counts only where the trust root allows TPM keys", func(t *testing.T) {
		// GIVEN environments foo, which allows TPM keys for break-glass, and bar, which does not
		// AND a TPM key baz
		made := trustroottest.NewWorld(t)
		baz := trustroottest.NewKey(t)
		for environment, declaration := range map[string]*trustroot.BreakGlass{
			"foo": {Keys: []trustroot.BreakGlassKey{{Key: baz.Line, Person: "fred", Storage: trustroot.TPM}}, TPM: true, PlanLifetime: plan.Duration(time.Hour)},
			"bar": {Keys: []trustroot.BreakGlassKey{{Key: trustroottest.SecurityKeyLine(t), Person: "fred", Storage: trustroot.FIDO2}}, PlanLifetime: plan.Duration(time.Hour)},
		} {
			made.Document.Environments[environment] = trustroot.Environment{
				Tier: trustroot.Production, Hosts: []string{}, Profiles: []string{}, Artifacts: map[string]trustroot.Rule{}, BreakGlass: declaration,
			}
		}
		root := trustroottest.Load(t, made.SignedBy(t, "fred", "garply"))

		// WHEN baz is looked up as a break-glass key for foo and for bar
		inFoo, fooErr := root.BreakGlassKey("foo", baz.Public, trustroottest.Epoch)
		_, barErr := root.BreakGlassKey("bar", baz.Public, trustroottest.Epoch)

		// THEN it is one for foo only, reported as a TPM key
		require.NoError(t, fooErr)
		require.Equal(t, trustroot.TPM, inFoo.Storage)
		require.ErrorContains(t, barErr, `does not break glass in the environment "bar"`)
	})
}
