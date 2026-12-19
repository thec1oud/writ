package store_test

import "testing"

func TestCreating(t *testing.T) {
	t.Run("an object that does not exist is created with exactly the bytes given", func(t *testing.T) {
		t.Skip("drafted: creates an absent object with the bytes given")

		// GIVEN an empty store
		// store := testkit.LocalStore(t)
		// AND the key foo and the bytes bar

		// WHEN foo is created
		// err := store.Create(ctx, "foo", bar)

		// THEN reading foo returns bar
	})

	t.Run("creating an object that exists fails and leaves it unchanged", func(t *testing.T) {
		t.Skip("drafted: refuses to create an object that exists")

		// GIVEN a store holding foo with the bytes bar
		// AND the bytes baz

		// WHEN foo is created with the bytes baz

		// THEN it fails with the store's already-exists error
		// AND reading foo still returns bar
	})

	t.Run("of many writers racing to create one object, exactly one succeeds", func(t *testing.T) {
		t.Skip("drafted: lets exactly one of many racing writers create an object")

		// GIVEN an empty store
		// AND sixteen writers, each with different bytes for the key foo

		// WHEN all create foo at once

		// THEN exactly one succeeds
		// AND foo holds that writer's bytes, whole
	})

	t.Run("a reader never sees a partly written object", func(t *testing.T) {
		t.Skip("drafted: never shows a partly written object")

		// GIVEN a writer creating foo with bytes large enough to be written in parts
		// AND a reader reading foo repeatedly meanwhile

		// WHEN the writer finishes

		// THEN every read returned either not found or all of the bytes
	})

	t.Run("the interface offers no way to change or delete an object", func(t *testing.T) {
		t.Skip("drafted: offers no way to change or delete an object")

		// GIVEN the store interface

		// WHEN its methods are listed by reflection

		// THEN none writes over or removes an existing object
	})
}

func TestReading(t *testing.T) {
	t.Run("a missing object is reported as not found, distinct from other failures", func(t *testing.T) {
		t.Skip("drafted: reports a missing object as not found")

		// GIVEN an empty store
		// AND the key foo

		// WHEN foo is read

		// THEN the error is the store's not-found error
	})

	t.Run("listing under a prefix returns the keys in order", func(t *testing.T) {
		t.Skip("drafted: lists keys under a prefix in order")

		// GIVEN a store holding runs/foo/events/1, 2 and 10
		// AND runs/bar/events/1

		// WHEN the keys under runs/foo/events/ are listed

		// THEN they are 1, 2, 10, in that order
		// AND bar's are not among them
	})
}

func TestLocalDirectory(t *testing.T) {
	t.Run("a key that would leave the store's directory is refused", func(t *testing.T) {
		t.Skip("drafted: refuses a key that leaves the store's directory")

		// GIVEN a local store in directory foo
		// AND each key, one case each:
		//   ../bar, /bar, bar/../../baz, a key holding a NUL byte

		// WHEN the key is created

		// THEN it is refused
		// AND nothing is written outside foo
	})

	t.Run("the local store reports that it offers no write-once retention", func(t *testing.T) {
		t.Skip("drafted: reports that the local store offers no write-once retention")

		// GIVEN a local store

		// WHEN its guarantees are asked for

		// THEN write-once retention is reported as absent
	})
}
