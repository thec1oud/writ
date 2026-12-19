# ADR 0052 — Each host's trust root is rotated as TUF rotates its root, with permissions written in Cedar, including reading and break-glass

- **Status:** Accepted
- **Deciders:** @dullkingsman
- **Date:** 2026-12-19
- **Supersedes:** [ADR 0045](0045-trust-root-rotated-as-tuf-roots-are-with-an-inspect-action.md)

## Context

ADR 0045 is restated here whole, with the additions break-glass makes
(ADR 0051), one more part of the fixed schema and one more action, and with
two more parts: the rules each artifact must meet, and how each host is
reached. ADR 0045
restated ADR 0022 with TUF's full rotation rule and the `inspect` action; its
reasons are kept below.

`writ-target` checks approvals, artifacts and actors against a policy: who may
approve each environment and how many must, which builders are accepted and how
their artifacts are verified, what AI agents may do. That policy is the root of
trust. If a deploy can change it, an attacker deploys a policy that trusts them.
If it is a file placed by hand, hosts drift apart and changes leave no proof.
If the host fetches it from the store, anyone with the store's credentials
rewrites it (ADR 0018).

The Update Framework solved the same problem for software repositories, and
ADR 0022 adopted its root rotation, but only half of it, which ADR 0045
corrected. The TUF specification
(client workflow, "Update the root role") requires that version N+1 of a root
be signed by a threshold of the keys in version N **and** by a threshold of the
keys in version N+1 itself, with each key counted once, and that its version be
exactly N+1. The second signature set proves the new admins hold their keys,
so a rotation cannot hand trust to keys nobody controls; the exact increment
lets a client that missed versions walk the chain one version at a time.

ADR 0037 makes every request that changes **or reveals** anything carry one of
the policy's actions, but ADR 0022's actions are all changes. Reading what a
host reports for planning, collecting a step's results and `writ status` had no
action to authorise them. Because the policy is signed and held on every host,
its format, actions included, is the most expensive thing writ can change later.

Break-glass (ADR 0051) lets a person deploy a local build to production
without provenance, as a declared exception. Whether an environment allows it,
whose keys may sign it and which kinds of key count is trust, so it belongs in
this document; who may invoke it is policy, and needs an action of its own so
that "who can break glass?" can be asked of the policy directly.

ADR 0051 binds trust to an artifact's producer rather than to the plugin that
fetched it, so the document holds, per environment and per artifact, what each
must carry. And ADR 0050 has `writ init-target` pin each host's SSH host key so
no connection trusts on first use, without saying where the pin is kept. Kept
on each deploying machine, every machine would have to learn every key by
itself, which is trust on first use again; kept here, every machine trusts the
keys the admins signed.

The rules themselves will grow. A product needs conditions (time windows,
resource tags, change freezes, separation of duties) and answers to questions
such as "can anyone approve production alone?".

## Decision

**Each host holds a trust root: a versioned document signed by policy admins.**

- `writ init-target` installs the first version.
- **Version N+1 is accepted only if it is signed by a threshold of the admins
  named in version N and by a threshold of the admins named in version N+1**,
  each key counted once, and only if its version is exactly N+1. A host that
  missed versions is given each one in turn and checks each step of the chain;
  only the newest must be unexpired.
- A deploy cannot change it; changing it is its own signed act, journaled.
- **A version's own signatures are its authority.** A host accepts a version
  that meets the rules above from a request signed by any principal the
  trust root names, whatever that principal may otherwise do, as a TUF client
  accepts a root from any mirror. `propose a new trust root` governs who may
  put a draft version forward for admins to sign; it is never needed to
  deliver a signed one.
- **Each version expires.** A host whose trust root has expired refuses
  everything except a new trust root, so a stale root, perhaps still trusting a
  revoked key, cannot be kept in force by withholding its successor.
- **Signers can be revoked**, entirely or from a point in time judged by an
  observer (ADR 0040).

**The document has two parts:**

- **A fixed, typed schema** for what identifies and verifies: policy admins and
  their threshold, signers and identities with their kinds (person, CI, agent),
  environments with their tiers (ADR 0039), hosts with their signing keys and
  secret recipients (ADRs 0030, 0037), and their pinned SSH host keys and
  deploy user (ADR 0050), the `writ-release` identity that
  `writ-target` upgrades must carry (ADR 0050), the Sigstore trusted roots it
  accepts and, for each environment, the rule each artifact must meet
  (ADR 0051), the access profiles steps may use (ADR 0044), the longest plan
  lifetime each tier allows (ADR 0048), for each environment that allows
  break-glass its keys, the persons they belong to, whether TPM keys count and
  the longest life of a break-glass plan (ADR 0051), and revocations.
- **Cedar policies** for who may do what: actions (**inspect**, plan, approve,
  apply, resume, retry, skip, decide an unknown step, open a gate, roll back,
  unlock, freeze, thaw, propose a new trust root, **break glass**), on which
  environments and resources, under which conditions. `writ-target`
  evaluates them with Cedar's official Go implementation.
- **`inspect`** covers every request that reveals and changes nothing: what a
  target runs and reports for planning, a run's recorded results, and status
  and drift. Making a plan is the controller's work and is authorised there as
  `plan`, and each host checks `plan` again against the principal who signed
  the plan's authorship (ADR 0046); what planning reads from a host, the host
  authorises as `inspect`. Because it changes nothing it is allowed while an
  environment is frozen; like everything else, it is refused while the trust
  root has expired.
- **`break glass`** is required of the person whose key signs a break-glass
  statement and of whoever applies the plan that carries it. Policy can grant
  it only to identities of kind person.

## Consequences

- No deploy can change whom a host trusts, and every change of trust is
  attributable and checkable on the host.
- A rotation needs the new admins' signatures as well as the old ones', so the
  admin set cannot be moved to keys that cannot sign.
- Losing more admin keys than the threshold allows means re-initialising hosts;
  admins should hold keys on separate devices.
- Every request a host answers is authorised, reading included, so a stolen
  deploy key cannot even list what a host runs.
- Cedar policies can be analysed, so separation of duties can be checked by a
  tool rather than by reading.
- `writ-target` carries the Cedar evaluator.

## Alternatives considered

- **Pinned SSH host keys in each deploying machine's `known_hosts`.**
  Rejected: each machine would trust each host the first time it connected,
  the trust on first use ADR 0050 rules out.

- **Break-glass as a condition on `apply`**, read from the request's context.
  Rejected: possible in Cedar, but "who can break glass?" would need every
  `apply` rule read, where an action of its own answers it directly.

- **Rotation signed by the current admins only**, as ADR 0022 decided.
  Rejected: TUF requires both sets for a reason; with one, a rotation can name
  admins who hold no keys and lock every host.
- **Any higher version accepted directly.** Rejected: a host could skip a
  version that revoked a key, and the chain of signatures would have gaps.
- **Reads unauthorised, or folded into `plan` and `apply`.** Rejected: ADR 0037
  requires an action for every revealing request, and a principal allowed to
  read results is not thereby allowed to plan.
- **A root-owned file placed by hand or by configuration management.**
  Rejected: hosts drift apart, changes leave no signed record, and root on one
  host changes trust silently.
- **The policy fetched from the store on each run.** Rejected: whoever holds the
  store's credentials could rewrite whom hosts trust.
- **The policy compiled into `writ-target`.** Rejected: every change would mean
  a rebuild, and the binary would differ per organisation.
- **A small typed rule set now, Cedar later.** Rejected: moving means migrating
  the format of a signed, quorum-rotated document on every host.
- **OPA and Rego.** Rejected: Rego is general-purpose and cannot be analysed
  for questions such as "who can approve production?", and the OPA library is a
  much larger dependency in a binary on every host.
- **Casbin.** Rejected: weaker conditions, no analysis, and not a format
  auditors or other tools recognise.
