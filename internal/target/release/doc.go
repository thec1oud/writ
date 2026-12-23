// Package release keeps the releases on a host. An artifact is installed once
// to releases/<digest>, whichever services and steps use it, extracted
// without leaving that directory, owned by the deploy user and read-only to
// the services that run it; a service's current is switched to a release by
// an atomic symlink rename after the release is verified again; and a release
// whose files no longer match is reported as drift (ADRs 0056, 0057, 0060).
package release
