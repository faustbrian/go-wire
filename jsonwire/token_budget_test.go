package jsonwire_test

import (
	"encoding/json"
	"errors"
	"strings"
	"testing"

	"github.com/faustbrian/go-wire/v3"
	"github.com/faustbrian/go-wire/v3/jsonwire"
)

func TestTokenLimitCountsNamesAndBothDelimiters(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		input string
		count int
	}{
		{`[]`, 2},
		{`{}`, 2},
		{`[1]`, 3},
		{`{"a":1}`, 4},
		{`{"a": []}`, 5},
		{` {"a":1,"b":[true,null]} `, 9},
		{`[{"x":false},{"x":null}]`, 10},
		{`{"\u0061":1,"a":2}`, 6},
	} {
		opts := jsonwire.DecodeOptions{MaxTokens: tc.count}
		var got json.RawMessage
		if err := jsonwire.Decode([]byte(tc.input), &got, opts); err != nil {
			t.Fatalf("exact token limit for %s: %v", tc.input, err)
		}
		opts.MaxTokens--
		got = json.RawMessage("unchanged")
		assertKind(t, jsonwire.DecodeReader(strings.NewReader(tc.input), &got, opts), wire.ErrSizeLimit)
		if string(got) != "unchanged" {
			t.Fatalf("over-budget decode wrote %s", got)
		}
	}
}

func TestTokenLimitIsIndependentOfValueCount(t *testing.T) {
	t.Parallel()

	payload := []byte(`{"a":[1e400]}`)
	// One object, one name, one array, one number and two closing delimiters.
	opts := jsonwire.DecodeOptions{MaxTokens: 6, MaxValues: 3, UseNumber: true}
	var got map[string][]any
	if err := jsonwire.Decode(payload, &got, opts); err != nil || len(got["a"]) != 1 || got["a"][0] != json.Number("1e400") {
		t.Fatalf("exact limits: %v, %v", got, err)
	}
	opts.MaxValues--
	assertKind(t, jsonwire.Validate(payload, opts), wire.ErrSizeLimit)
	opts = jsonwire.DecodeOptions{MaxTokens: 5}
	members, err := jsonwire.ObjectMembers(payload, opts)
	assertKind(t, err, wire.ErrSizeLimit)
	if members != nil {
		t.Fatal("returned partial members")
	}
	err = jsonwire.ValidateReader(strings.NewReader(string(payload)), opts)
	var diagnostic *wire.Error
	if !errors.Is(err, wire.ErrSizeLimit) || !errors.As(err, &diagnostic) || diagnostic.Op != "validate" {
		t.Fatalf("ValidateReader token refusal: %v", err)
	}
}

func TestTokenLimitBeforeNamePolicy(t *testing.T) {
	t.Parallel()

	var names []string
	var target any
	err := jsonwire.DecodeReaderWithNameCheck(strings.NewReader(`{"a":1,"b":2}`), &target, jsonwire.DecodeOptions{MaxTokens: 3}, func(name string) bool {
		names = append(names, name)
		return true
	})
	assertKind(t, err, wire.ErrSizeLimit)
	if len(names) != 1 || names[0] != "a" || target != nil {
		t.Fatalf("names %v, target %v", names, target)
	}
	if err := jsonwire.Validate([]byte("null "), jsonwire.DecodeOptions{MaxTokens: 1}); err != nil {
		t.Fatal(err)
	}
}
