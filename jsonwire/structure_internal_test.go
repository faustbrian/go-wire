package jsonwire

import (
	"encoding/json"
	"errors"
	"strings"
	"testing"

	"github.com/faustbrian/go-wire/v3"
)

func TestMemberExtractionRejectsInterruptedObjects(t *testing.T) {
	t.Parallel()

	for _, input := range []string{
		"", `{"first":1`, `{"first":1]`, `{"first":1, "second`, `{"first":1, "second":[`,
	} {
		got, err := decodeMembers(json.NewDecoder(strings.NewReader(input)))
		if !errors.Is(err, wire.ErrParse) || got != nil {
			t.Fatalf("interrupted object %q: members %v, error %v", input, got, err)
		}
	}
}

// TestSubtreeAtDepthLimit exercises the walker's own cap even on Go
// versions whose Token method stops at the limit before the walker does.
func TestSubtreeAtDepthLimit(t *testing.T) {
	t.Parallel()

	for _, raw := range []string{"[]", "{}", "[0]"} {
		var walk structure
		if err := walk.value(json.NewDecoder(strings.NewReader(raw)), maxNestedLevelsLimit-1); err != nil {
			t.Fatalf("last permitted container %s: %v", raw, err)
		}
	}
	for _, raw := range []string{"[{}]", `{"key":[]}`} {
		var walk structure
		err := walk.value(json.NewDecoder(strings.NewReader(raw)), maxNestedLevelsLimit-1)
		if !errors.Is(err, wire.ErrParse) {
			t.Fatalf("container above the nesting limit %s: %v", raw, err)
		}
	}
}
