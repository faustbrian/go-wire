package jsonwire_test

import (
	"testing"

	"github.com/faustbrian/go-wire/v3/jsonwire"
)

func TestValidUnicode(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		payload string
		want    bool
	}{
		{`{"\uD800\uDC00":["\uDbFf\udFfF","🚀","�","\uFFFD"]}`, true},
		{`"\uD7FF\uE000\u0000"`, true},
		{`"\\uD800\"\\uDC00"`, true},
		{`{"a":1e999,"a":2} []`, true}, // JSON syntax is checked separately.
		{"", true},
		{`"\`, false},
		{"\"\xff\"", false},
		{"{\"\xed\xa0\x80\":0}", false},
		{`{"\uD800":1}`, false},
		{`["\uDFFF"]`, false},
		{`"\uDC00\uD800"`, false},
		{`"\\\ud800"`, false},
		{`"\uD800\\uDC00"`, false},
		{`"\ud800\ud800"`, false},
		{`"\ud800\u0000"`, false},
		{`["\ud800","\udc00"]`, false},
		{`["\u0061","\uD800"]`, false},
		{`{"\ud800\udc00":"\udc00"}`, false},
		{`"\ud800\uDC0g"`, false},
		{`"\u00xx"`, false},
		{`"\u001`, false},
		{`"\ud800\udc`, false},
	} {
		payload := []byte(tc.payload)
		if got := jsonwire.ValidUnicode(payload); got != tc.want {
			t.Errorf("ValidUnicode(%q) = %t, want %t", tc.payload, got, tc.want)
		}
		if string(payload) != tc.payload {
			t.Errorf("ValidUnicode changed %q to %q", tc.payload, payload)
		}
	}
}

func TestDecodeStillReplacesUnpairedSurrogates(t *testing.T) {
	t.Parallel()

	var got map[string]string
	if err := jsonwire.Decode([]byte(`{"\uD800":"\udfff"}`), &got, jsonwire.DecodeOptions{}); err != nil {
		t.Fatal(err)
	}
	if got["�"] != "�" {
		t.Fatalf("Decode = %#v, want U+FFFD for both name and value", got)
	}
}
