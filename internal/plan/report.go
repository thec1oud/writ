package plan

// Report is what one target says, for planning and for showing a plan, of
// what it runs now. It holds metadata only: which release each service runs
// and which secret versions were delivered to it, never a secret's value.
type Report struct {
	// Target is the reporting target's name.
	Target string
	// Services are what the target runs, by service. A service missing here
	// runs no release on the target.
	Services map[string]ServiceReport
	// CredentialsEncrypted says whether the target's systemd encrypts
	// credentials at rest for writ, as writ init-target installed it
	// (ADR 0049).
	CredentialsEncrypted bool
}

// ServiceReport is what one service runs on one target.
type ServiceReport struct {
	// Runs is the release current points to; empty for none.
	Runs Digest
	// Delivered are the secrets last delivered to the service, by secret.
	Delivered map[string]Delivered
}

// Delivered is one secret as it was last delivered to a service: by version
// and form, never by value.
type Delivered struct {
	// Version is the version delivered.
	Version string
	// Form is credential, file or env.
	Form string
	// Name is the credential's name, the file's path or the variable's name.
	Name string
}
