package xmlwire_test

import (
	"errors"
	"math"
	"testing"

	"github.com/faustbrian/go-wire/v3"
	"github.com/faustbrian/go-wire/v3/xmlwire"
)

type limitedValue struct {
	Value string `xml:"value"`
}

func TestEncodeEnforcesOutputLimit(t *testing.T) {
	t.Parallel()

	value := limitedValue{Value: "bounded"}
	payload, err := xmlwire.Encode(value, xmlwire.EncodeOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := xmlwire.Encode(value, xmlwire.EncodeOptions{MaxBytes: int64(len(payload) - 1)}); !errors.Is(err, wire.ErrSizeLimit) || !errors.Is(err, xmlwire.ErrPayloadTooLarge) {
		t.Fatalf("boundary error = %v", err)
	}
	if got, err := xmlwire.Encode(value, xmlwire.EncodeOptions{MaxBytes: int64(len(payload))}); err != nil || string(got) != string(payload) {
		t.Fatalf("exact Encode() = %q, %v", got, err)
	}
	for _, charset := range []string{"utf-8", "windows-1252"} {
		for _, limit := range []int64{-1, math.MinInt64, math.MinInt64 / 2} {
			got, err := xmlwire.Encode(value, xmlwire.EncodeOptions{Charset: charset, MaxBytes: limit})
			if got != nil || !errors.Is(err, wire.ErrValidation) {
				t.Fatalf("Encode(%s, limit %d) = %q, %v; want no output and validation error", charset, limit, got, err)
			}
		}
	}
	if _, err := xmlwire.Encode(value, xmlwire.EncodeOptions{MaxBytes: 1, IncludeHeader: true}); !errors.Is(err, wire.ErrSizeLimit) {
		t.Fatalf("header error = %v", err)
	}
}
