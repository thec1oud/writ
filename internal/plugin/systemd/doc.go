// Package systemd is the first driver: a plugin that reaches writ-target on
// each host over SSH, through the forced command, sending a verb and a signed
// request on standard input. It trusts only the host key pinned by
// init-target, and nothing it does depends on the connection staying up while
// a step runs (ADRs 0019, 0024).
package systemd
