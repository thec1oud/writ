// Package release keeps the releases on a host. An artifact is installed to
// releases/<digest>, extracted without leaving that directory, owned by the
// deploy user and read-only to the services that run it; current is switched
// to a release by an atomic symlink rename after the release is verified
// again; and a release whose files no longer match is reported as drift
// (ADRs 0027, 0038).
package release
