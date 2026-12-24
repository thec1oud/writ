package action_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/thec1oud/writ/internal/action"
	"github.com/thec1oud/writ/internal/name"
)

func TestNaming(t *testing.T) {
	t.Run("every action is written as a name, and named once", func(t *testing.T) {
		// GIVEN every action
		all := action.All()

		// WHEN each is read
		seen := map[action.Action]bool{}
		for _, each := range all {
			// THEN it is a name, valid, and not seen before
			require.True(t, name.Valid(string(each)), each)
			require.True(t, each.Valid(), each)
			require.False(t, seen[each], each)
			seen[each] = true
		}
		// AND there are the fifteen of ADR 0052
		require.Len(t, seen, 15)
	})

	t.Run("an action outside the policy's is not valid, nor requested", func(t *testing.T) {
		// GIVEN the action foo
		foo := action.Action("foo")

		// WHEN it is checked

		// THEN it is neither valid nor requested
		require.False(t, foo.Valid())
		require.False(t, foo.Requested())
	})
}
