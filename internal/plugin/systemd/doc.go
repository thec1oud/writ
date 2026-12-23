// Package systemd is the first driver: a plugin that reaches writ-target on
// each host over SSH, through the forced command, sending a verb and a signed
// request on standard input. It trusts only the host key the trust root pins
// for the host, and nothing it does depends on the connection staying up
// while a step runs (ADRs 0024, 0050, 0052).
package systemd
