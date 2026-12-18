// Package plugin is the glue between a plugin and writ over hashicorp/go-plugin:
// the handshake, the gRPC services made from the protobuf contract, and the
// helpers a plugin's main calls to serve them (ADRs 0003, 0024).
package plugin
