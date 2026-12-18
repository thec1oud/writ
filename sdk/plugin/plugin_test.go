package plugin_test

import "testing"

func TestHandshake(t *testing.T) {
	t.Run("a plugin whose handshake does not match is refused before any call", func(t *testing.T) {
		t.Skip("drafted: refuses a plugin whose handshake does not match")

		// GIVEN a plugin foo built against the contract, one case each:
		//   with the right handshake (accepted),
		//   with another magic cookie,
		//   with a protocol version writ does not speak

		// WHEN writ starts foo

		// THEN only the first is accepted
		// AND each other is refused, naming the mismatch, before any call
	})

	t.Run("a plugin run directly, not by writ, refuses to serve", func(t *testing.T) {
		t.Skip("drafted: refuses to serve when not started by writ")

		// GIVEN a plugin binary foo

		// WHEN foo is run from a shell without writ's handshake

		// THEN it exits with a message saying it is a writ plugin
	})
}

func TestServing(t *testing.T) {
	t.Run("a plugin reports its kind and contributes its schema fragment", func(t *testing.T) {
		t.Skip("drafted: reports a plugin's kind and schema fragment")

		// GIVEN a plugin foo of kind builder with the schema fragment bar

		// WHEN writ asks foo to describe itself

		// THEN it reports builder and bar
	})
}
