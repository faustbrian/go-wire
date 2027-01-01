package jsonwire_test

import (
	"bytes"
	"errors"
	"strings"
	"testing"

	"github.com/faustbrian/go-wire/v3"
	"github.com/faustbrian/go-wire/v3/jsonwire"
)

func TestObjectMembersPreserveInputOrderAndOwnedValues(t *testing.T) {
	t.Parallel()

	input := []byte(` {"z" : 9007199254740993, "a": { "x":1, "x":2 }, "\u007a":"\u0041", "Z":null, "":[ 1e500 ]} `)
	members, err := jsonwire.ObjectMembers(input, jsonwire.DecodeOptions{MaxBytes: int64(len(input))})
	if err != nil {
		t.Fatal(err)
	}
	clear(input)
	names := []string{"z", "a", "z", "Z", ""}
	values := []string{"9007199254740993", `{ "x":1, "x":2 }`, `"\u0041"`, "null", "[ 1e500 ]"}
	if len(members) != len(names) {
		t.Fatalf("got %d members", len(members))
	}
	for i, member := range members {
		if member.Name != names[i] || string(member.Value) != values[i] {
			t.Fatalf("unexpected member at position %d", i)
		}
	}
}

func TestObjectMembersRejectWholeDocumentWithoutPartialResults(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		input   string
		options jsonwire.DecodeOptions
		want    error
	}{
		{"", jsonwire.DecodeOptions{}, wire.ErrParse},
		{`{"x":1,"y":`, jsonwire.DecodeOptions{}, wire.ErrParse},
		{`{"x":1} null`, jsonwire.DecodeOptions{}, wire.ErrParse},
		{`[{}]`, jsonwire.DecodeOptions{}, wire.ErrValidation},
		{`null`, jsonwire.DecodeOptions{}, wire.ErrValidation},
		{`{}`, jsonwire.DecodeOptions{MaxBytes: -1}, wire.ErrValidation},
		{`{}`, jsonwire.DecodeOptions{MaxTokens: -1}, wire.ErrValidation},
		{`{}`, jsonwire.DecodeOptions{MaxTokens: 1}, wire.ErrSizeLimit},
		{`{}`, jsonwire.DecodeOptions{MaxBytes: 1}, wire.ErrSizeLimit},
		{`{"x":1,"x":2}`, jsonwire.DecodeOptions{MaxObjectMembers: 1}, wire.ErrSizeLimit},
		{`{"x":[1,2]}`, jsonwire.DecodeOptions{MaxArrayElements: 1}, wire.ErrSizeLimit},
		{`{"x":{"a":1,"\u0061":2}}`, jsonwire.DecodeOptions{DisallowDuplicateNames: true}, wire.ErrValidation},
	} {
		members, err := jsonwire.ObjectMembers([]byte(tc.input), tc.options)
		if !errors.Is(err, tc.want) || members != nil {
			t.Fatalf("input %q: members %v, error %v, want %v", tc.input, members, err, tc.want)
		}
	}
}

func TestObjectMembersFollowUTF8PolicyWithoutRewritingValues(t *testing.T) {
	t.Parallel()
	input := []byte("{\"\xff\":\"\xfe\"}")
	if _, err := jsonwire.ObjectMembers(input, jsonwire.DecodeOptions{}); !errors.Is(err, wire.ErrParse) {
		t.Fatal(err)
	}
	members, err := jsonwire.ObjectMembers(input, jsonwire.DecodeOptions{ReplaceInvalidUTF8: true})
	if err != nil || len(members) != 1 || members[0].Name != "\ufffd" || !bytes.Equal(members[0].Value, []byte("\"\xfe\"")) {
		t.Fatalf("replacement changed raw data: %v", err)
	}
	empty, err := jsonwire.ObjectMembers([]byte("{}"), jsonwire.DecodeOptions{})
	if err != nil || len(empty) != 0 {
		t.Fatalf("empty object: %v", err)
	}
}

func TestObjectMembersKeepNestedAdmissionWhenValuesStayRaw(t *testing.T) {
	t.Parallel()
	const input = `{"context":[{"quantity":1e500,"quantity":1}]}`
	members, err := jsonwire.ObjectMembers([]byte(input), jsonwire.DecodeOptions{})
	if err != nil || len(members) != 1 || string(members[0].Value) != `[{"quantity":1e500,"quantity":1}]` {
		t.Fatalf("unrestricted admission: %v", err)
	}
	for _, options := range []jsonwire.DecodeOptions{
		{MaxNestedLevels: 2},
		{MaxValues: 4},
		{MaxObjectMembers: 1},
		{MaxNumberBytes: 4},
		{MaxValueDepth: 2},
	} {
		got, err := jsonwire.ObjectMembers([]byte(input), options)
		if !errors.Is(err, wire.ErrSizeLimit) || got != nil {
			t.Fatalf("nested limit ignored: %+v, %v", options, err)
		}
	}
	// The outer object consumes one of encoding/json's 10,000 levels.
	deep := `{"value":` + strings.Repeat("[", 9999) + "1" + strings.Repeat("]", 9999) + `}`
	if _, err := jsonwire.ObjectMembers([]byte(deep), jsonwire.DecodeOptions{}); err != nil {
		t.Fatalf("valid nesting refused: %v", err)
	}
	overflow := strings.Replace(deep, "1", "[1]", 1)
	if got, err := jsonwire.ObjectMembers([]byte(overflow), jsonwire.DecodeOptions{}); !errors.Is(err, wire.ErrParse) || got != nil {
		t.Fatalf("invalid nesting admitted: %v", err)
	}
}
