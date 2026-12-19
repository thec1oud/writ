// Package fetch reads secrets on the host: the fixed fetchers built into
// writ-target for SOPS files, decrypted with the host's own age key, and for
// OpenBao, authenticated with the host's own identity. It reads only the values
// the approved plan references, at their pinned versions, renews and revokes
// leased credentials, delivers each value in its declared mode, and registers
// every delivered value for masking (ADRs 0030, 0049).
package fetch
