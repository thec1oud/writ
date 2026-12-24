package action

// Action is one of the policy's actions.
type Action string

// The actions of ADR 0052, as ADR 0063 names them.
const (
	Inspect          Action = "inspect"
	Plan             Action = "plan"
	Approve          Action = "approve"
	Apply            Action = "apply"
	Resume           Action = "resume"
	Retry            Action = "retry"
	Skip             Action = "skip"
	Decide           Action = "decide"
	OpenGate         Action = "open-gate"
	RollBack         Action = "roll-back"
	Unlock           Action = "unlock"
	Freeze           Action = "freeze"
	Thaw             Action = "thaw"
	ProposeTrustRoot Action = "propose-trust-root"
	BreakGlass       Action = "break-glass"
)

// All returns every action, in the order ADR 0052 lists them.
func All() []Action {
	return []Action{
		Inspect, Plan, Approve, Apply, Resume, Retry, Skip, Decide, OpenGate,
		RollBack, Unlock, Freeze, Thaw, ProposeTrustRoot, BreakGlass,
	}
}

// Valid reports whether the action is one of the policy's.
func (action Action) Valid() bool {
	for _, known := range All() {
		if action == known {
			return true
		}
	}
	return false
}

// OfRun reports whether the action acts on a run, and so names the run, its
// plan and the lease epoch (ADR 0064).
func (action Action) OfRun() bool {
	switch action {
	case Apply, Resume, Retry, Skip, Decide, OpenGate, RollBack:
		return true
	}
	return false
}

// OnStep reports whether the action acts on one step of a run.
func (action Action) OnStep() bool {
	switch action {
	case Retry, Skip, Decide, OpenGate:
		return true
	}
	return false
}

// Requested reports whether a host is ever asked to perform the action:
// plan, approve, propose-trust-root and break-glass are authorised from
// attestations, never requested of a host (ADR 0064).
func (action Action) Requested() bool {
	switch action {
	case Plan, Approve, ProposeTrustRoot, BreakGlass:
		return false
	}
	return action.Valid()
}

// NeedsReason reports whether the action changes something, and so carries
// a reason (ADR 0031).
func (action Action) NeedsReason() bool {
	switch action {
	case Approve, Apply, Skip, Decide, RollBack, Unlock, Freeze, Thaw:
		return true
	}
	return false
}
