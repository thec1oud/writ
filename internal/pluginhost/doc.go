// Package pluginhost starts and talks to plugins: the built-in ones, launched
// from the writ binary itself as writ plugin <name>, and plugins from
// elsewhere, pinned in a lock file by signing identity and checksum. Every
// plugin starts with a cleared environment and receives only the
// configuration it declares, and a plugin that fails cannot take the
// controller down (ADR 0024).
package pluginhost
