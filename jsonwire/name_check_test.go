package jsonwire_test

import (
	"encoding/json"
	"errors"
	"strings"
	"testing"

	"github.com/faustbrian/go-wire/v3"
	"github.com/faustbrian/go-wire/v3/jsonwire"
)

func TestReaderNameCheckBeforeAssignment(t *testing.T) {
	t.Parallel()
	accept := func(name string) bool { return name == strings.ToLower(name) }
	for _, input := range []string{
		`{"PrivateName":1}`, `{"items":[{"ok":1},{"\u0050rivateName":2}]}`,
	} {
		target := json.RawMessage("unchanged")
		err := jsonwire.DecodeReaderWithNameCheck(strings.NewReader(input), &target, jsonwire.DecodeOptions{}, accept)
		assertKind(t, err, wire.ErrValidation)
		cause := errors.Unwrap(err)
		if cause == nil || strings.Contains(cause.Error(), "PrivateName") || string(target) != "unchanged" {
			t.Fatal("name refusal changed the destination or disclosed a name")
		}
	}
}

func TestReaderNameCheckUsesDecodedNames(t *testing.T) {
	t.Parallel()
	accept := func(name string) bool { return name == strings.ToLower(name) }
	var target map[string]string
	input := `{"\u00e9":"UPPER","":"unchanged"}`
	if err := jsonwire.DecodeReaderWithNameCheck(strings.NewReader(input), &target, jsonwire.DecodeOptions{}, accept); err != nil {
		t.Fatal(err)
	}
	if target["é"] != "UPPER" || target[""] != "unchanged" {
		t.Fatal("check changed a name or value")
	}
	assertKind(t, jsonwire.DecodeReaderWithNameCheck(strings.NewReader(`{"items":[{"É":1}]}`), &target, jsonwire.DecodeOptions{}, accept), wire.ErrValidation)
	invalid := "{\"\xff\":\"value\"}"
	replacement := func(name string) bool { return name == "\uFFFD" }
	options := jsonwire.DecodeOptions{ReplaceInvalidUTF8: true}
	if err := jsonwire.DecodeReaderWithNameCheck(strings.NewReader(invalid), &target, options, replacement); err != nil {
		t.Fatal(err)
	}
	if target["\uFFFD"] != "value" {
		t.Fatal("name replacement disagrees with decoding")
	}
}

func TestReaderNameCheckPreservesDecodeOptions(t *testing.T) {
	t.Parallel()
	var target map[string]any
	input := `{"id":9007199254740993}`
	options := jsonwire.DecodeOptions{UseNumber: true, DisallowDuplicateNames: true}
	accept := func(name string) bool { return name == "id" }
	if err := jsonwire.DecodeReaderWithNameCheck(strings.NewReader(input), &target, options, accept); err != nil {
		t.Fatal(err)
	}
	if target["id"] != json.Number("9007199254740993") {
		t.Fatal("lost number precision")
	}
	assertKind(t, jsonwire.DecodeReaderWithNameCheck(strings.NewReader(`{"id":1,"\u0069d":2}`), &target, options, accept), wire.ErrValidation)
	options.MaxBytes = 1
	assertKind(t, jsonwire.DecodeReaderWithNameCheck(strings.NewReader(input), &target, options, func(string) bool {
		t.Fatal("checked names before size admission")
		return true
	}), wire.ErrSizeLimit)
}
