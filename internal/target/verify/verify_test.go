package verify_test

import "testing"

func TestDigest(t *testing.T) {
	t.Run("an artifact is accepted only when its bytes match its digest", func(t *testing.T) {
		t.Skip("drafted: accepts an artifact only when it matches its digest")

		// GIVEN an artifact foo and its SHA-256 digest, computed in the test
		// AND, one case each:
		//   foo unchanged,
		//   foo with one byte changed,
		//   foo truncated by one byte

		// WHEN it is verified against the digest

		// THEN only the unchanged foo is accepted
	})

	t.Run("a digest in an algorithm the verifier does not support is refused", func(t *testing.T) {
		t.Skip("drafted: refuses an unsupported digest algorithm")

		// GIVEN an artifact foo named by its md5 digest

		// WHEN it is verified

		// THEN it is refused, naming the algorithm
	})
}

func TestKeySignatures(t *testing.T) {
	t.Run("an artifact is accepted only with a signature by the key its rule names", func(t *testing.T) {
		t.Skip("drafted: accepts an artifact signed by the key its rule names")

		// GIVEN an artifact qux whose rule in environment bar is a signature by the key baz
		// AND qux signed, one case each:
		//   by baz,
		//   by another key,
		//   by baz, which the trust root revokes,
		//   not at all

		// WHEN qux is verified for bar

		// THEN only the signature by an unrevoked baz is accepted
	})
}

func TestSigstoreBundles(t *testing.T) {
	t.Run("a bundle is accepted only when its certificate names every identity the rule requires", func(t *testing.T) {
		t.Skip("drafted: accepts a bundle only with every identity the rule requires")

		// GIVEN an artifact foo whose rule names the OIDC issuer bar, the repository baz with
		// its immutable identifier, the workflow file qux and the ref quux
		// sigstore := testkit.VirtualSigstore(t)
		// AND a bundle for an artifact whose certificate names, one case each:
		//   all of them (accepted),
		//   another issuer,
		//   the repository name baz with another identifier,
		//   the owner's name with another owner identifier,
		//   another workflow file in baz,
		//   the workflow qux at another ref,
		//   a self-hosted runner, where the rule does not allow one

		// WHEN the bundle is verified
		// err := verify.Bundle(ctx, bundle, rule, root)

		// THEN only the first is accepted
		// AND each refusal names the field that did not match
	})

	t.Run("a ref prefix matches only refs below it", func(t *testing.T) {
		t.Skip("drafted: matches a ref prefix only below it")

		// GIVEN an artifact foo whose rule names the ref prefix refs/heads/hotfix/
		// AND bundles whose certificates name, one case each:
		//   refs/heads/hotfix/bar (accepted),
		//   refs/heads/hotfix,
		//   refs/heads/hotfixbar,
		//   refs/heads/baz/hotfix/bar

		// WHEN each bundle is verified

		// THEN only the first is accepted
		// AND each refusal names the ref
	})

	t.Run("a bundle from an instance the trust root does not pin is refused", func(t *testing.T) {
		t.Skip("drafted: refuses a bundle from an unpinned Sigstore instance")

		// GIVEN a trust root pinning the trusted root of instance foo
		// AND a valid bundle issued by instance bar

		// WHEN the bundle is verified

		// THEN it is refused, naming the certificate's issuer
	})

	t.Run("a bundle needs the observer timestamp its rule requires", func(t *testing.T) {
		t.Skip("drafted: requires the observer timestamp the rule names")

		// GIVEN, one case each:
		//   a rule requiring transparency-log inclusion, and a bundle without it,
		//   a rule requiring a signed certificate timestamp, and a certificate without one,
		//   a rule requiring a timestamp authority's timestamp, and a bundle without it,
		//   a bundle whose only time is one the signer states

		// WHEN the bundle is verified

		// THEN it is refused, naming the missing evidence
	})

	t.Run("a certificate must have been valid at the observed time", func(t *testing.T) {
		t.Skip("drafted: checks certificate validity at the observed time")

		// GIVEN a bundle whose certificate was valid from foo to bar
		// AND an observer timestamp, one case each:
		//   between foo and bar (accepted),
		//   after bar

		// WHEN the bundle is verified

		// THEN it is accepted only when the observed time lies between foo and bar
	})

	t.Run("verifying a bundle makes no network call", func(t *testing.T) {
		t.Skip("drafted: verifies a bundle with no network call")

		// GIVEN a host whose network is closed to everything
		// AND a valid bundle with its evidence

		// WHEN the bundle is verified

		// THEN it is accepted
		// AND no connection was attempted
	})
}

func TestProvenance(t *testing.T) {
	t.Run("provenance is accepted only when it describes the artifact and the build its rule names", func(t *testing.T) {
		t.Skip("drafted: accepts provenance only for the artifact and its rule's build")

		// GIVEN an artifact qux whose rule names the workflow bar at the ref baz
		// AND a signed SLSA v1 provenance statement whose, one case each:
		//   fields all match (accepted),
		//   predicate type is not SLSA provenance v1,
		//   subject digest is not qux's,
		//   build type is not the rule's,
		//   workflow or ref in its external parameters differs from bar or baz,
		//   external parameters hold a field the rule does not recognise,
		//   source commit is missing

		// WHEN qux's provenance is verified
		// err := verify.Provenance(ctx, artifact, statement, rule)

		// THEN only the first is accepted
		// AND each refusal names the field that did not match
	})

	t.Run("the builder is identified by its signing certificate together with an accepted builder.id", func(t *testing.T) {
		t.Skip("drafted: identifies the builder by certificate and builder.id together")

		// GIVEN an artifact foo whose rule names the workflow bar and the builder.id baz
		// AND provenance, one case each:
		//   signed by a certificate issued to bar, claiming baz (accepted),
		//   signed by a certificate issued to the workflow qux, claiming baz,
		//   signed by a certificate issued to bar, claiming the builder.id quux

		// WHEN it is verified

		// THEN only the first is accepted
		// AND each refusal names the identity that did not match
	})

	t.Run("verified provenance reports the commit and workflow for the approver to see", func(t *testing.T) {
		t.Skip("drafted: reports the verified commit and workflow")

		// GIVEN provenance for artifact foo from repository bar, workflow baz,
		// ref qux and commit quux

		// WHEN it is verified

		// THEN the result names bar, baz, qux and quux
	})
}

func TestRules(t *testing.T) {
	t.Run("the check is the one the trust root sets for the artifact, whatever the plan or builder says", func(t *testing.T) {
		t.Skip("drafted: uses the trust root's rule, never the plan's or the builder's")

		// GIVEN an artifact foo whose rule in environment bar is a signature by the key baz
		// AND a plan for bar naming foo's digest only, with no check of its own

		// WHEN foo is verified for bar

		// THEN the signature by baz is required
	})

	t.Run("the same artifact passes the same rule wherever it was fetched from", func(t *testing.T) {
		t.Skip("drafted: verifies an artifact the same way whatever its source")

		// GIVEN an artifact foo with its provenance, meeting its rule in environment bar
		// AND foo's bytes fetched, one case each, from:
		//   an OCI registry,
		//   a release page,
		//   a file on the deploying machine

		// WHEN foo is verified for bar

		// THEN each is accepted
		// AND the source appears in no part of the decision
	})

	t.Run("another artifact's build does not pass this artifact's rule", func(t *testing.T) {
		t.Skip("drafted: refuses a build by another artifact's producer")

		// GIVEN artifacts foo and bar, whose rules in environment baz name the repositories qux and quux
		// AND a build from quux, with valid provenance, presented as foo

		// WHEN it is verified as foo for baz

		// THEN it is refused, naming the repository
	})

	t.Run("a production environment never accepts an artifact on a signature or digest alone", func(t *testing.T) {
		t.Skip("drafted: never accepts a signature or digest alone in production")

		// GIVEN an environment foo of tier production
		// AND an artifact bar signed with a key the trust root names, without provenance

		// WHEN bar is verified for foo

		// THEN it is refused, naming the missing provenance
	})

	t.Run("an artifact with no rule in the environment is refused", func(t *testing.T) {
		t.Skip("drafted: refuses an artifact with no rule in the environment")

		// GIVEN an artifact foo with a rule in environment bar only
		// AND an environment baz

		// WHEN foo is verified for baz

		// THEN it is refused, naming foo and baz
	})
}

func TestBreakGlass(t *testing.T) {
	t.Run("production accepts an artifact without provenance only under a valid break-glass", func(t *testing.T) {
		t.Skip("drafted: accepts a break-glass artifact only when every condition holds")

		// GIVEN an environment foo of tier production that allows break-glass with the FIDO2 key bar
		// AND an artifact baz without provenance, with a break-glass statement that is, one case each:
		//   signed by bar with a touch and a PIN, naming baz and foo (accepted),
		//   signed by bar with a touch but no PIN,
		//   signed by bar with neither,
		//   signed by a key foo does not name for break-glass,
		//   signed by bar, which the trust root revokes,
		//   naming another artifact's digest,
		//   naming another environment,
		//   missing

		// WHEN baz is verified for foo

		// THEN only the first is accepted
		// AND each refusal names the condition that failed
	})

	t.Run("a break-glass is accepted only where the approved plan names it", func(t *testing.T) {
		t.Skip("drafted: accepts a break-glass only as the approved plan names it")

		// GIVEN a production environment foo that allows break-glass with the key bar
		// AND an artifact baz without provenance, with a valid break-glass statement qux by bar
		// AND an approved plan for foo installing baz that, one case each:
		//   names qux by its digest (accepted),
		//   names no break-glass statement,
		//   names another statement's digest

		// WHEN baz is verified for the plan

		// THEN only the first is accepted
		// AND each refusal names the plan's hash
	})

	t.Run("a TPM key's break-glass is accepted only where TPM keys are allowed", func(t *testing.T) {
		t.Skip("drafted: accepts a TPM key's break-glass only where allowed")

		// GIVEN the TPM key foo
		// AND production environments bar, which allows TPM keys for break-glass, and baz, which does not
		// AND an artifact with a break-glass statement by foo for each

		// WHEN the artifact is verified for bar and for baz

		// THEN it is accepted for bar, reported as a TPM key's
		// AND refused for baz, naming the kind of key
	})

	t.Run("break-glass never installs or upgrades writ-target", func(t *testing.T) {
		t.Skip("drafted: never accepts break-glass for writ-target itself")

		// GIVEN a writ-target binary foo without writ's release provenance
		// AND a valid break-glass statement for foo

		// WHEN foo is offered as an upgrade

		// THEN it is refused, naming the missing provenance
	})
}
