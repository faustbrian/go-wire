package xmlwire_test

import (
	"bytes"
	"errors"
	"io"
	"strings"
	"testing"
	"testing/iotest"

	wire "github.com/faustbrian/go-wire/v3"
	"github.com/faustbrian/go-wire/v3/xmlwire"
)

func TestDecodeFirstWithCharsetKeepsTheConvertedSuffix(t *testing.T) {
	t.Parallel()
	// A partner-specific alias is not accepted by the document allowlist.
	const declaration = `<?xml version="1.0" encoding="X-Partner"?>`
	const contents = "<office>\x80</office><next>\xe4</next>"
	input := strings.NewReader(declaration + contents)
	limit := int64(input.Len())
	convert := func(label string, source io.Reader) (io.Reader, error) {
		if label != "X-Partner" {
			return nil, errors.New("unexpected charset")
		}
		return xmlwire.CharsetReader("windows-1252", source)
	}

	var first, second string
	decoder, err := xmlwire.DecodeFirstWithCharset(input, &first, limit, convert)
	if err != nil || decoder == nil || !decoder.Strict || first != "€" || input.Len() != 0 {
		t.Fatalf("first element: %q, err=%v, unread bytes=%d", first, err, input.Len())
	}
	if err = decoder.Decode(&second); err != nil || second != "ä" {
		t.Fatalf("suffix element: %q, err=%v", second, err)
	}
	if err = decoder.Decode(&second); !errors.Is(err, io.EOF) {
		t.Fatalf("remaining suffix: %v", err)
	}
}

func TestDecodeFirstWithCharsetAdmitsRawInputBeforeConversion(t *testing.T) {
	t.Parallel()
	const element = `<?xml version="1.0" encoding="ISO-8859-1"?>` + "<name>R\xe4m\xe4</name>"
	for _, tc := range []struct {
		name  string
		input io.Reader
		max   int64
		want  error
	}{
		{"oversized suffix", strings.NewReader(element + "!"), int64(len(element)), wire.ErrSizeLimit},
		{"invalid limit", strings.NewReader(element), -1, wire.ErrValidation},
		{"last read", iotest.DataErrReader(io.MultiReader(strings.NewReader(element), iotest.ErrReader(errors.New("late read")))), 0, wire.ErrParse},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			got := "unchanged"
			convert := func(string, io.Reader) (io.Reader, error) {
				t.Fatal("conversion started before byte admission")
				return nil, io.ErrUnexpectedEOF
			}
			decoder, err := xmlwire.DecodeFirstWithCharset(tc.input, &got, tc.max, convert)
			if decoder != nil || !errors.Is(err, tc.want) || got != "unchanged" {
				t.Fatalf("first failed admission: target=%q error=%v", got, err)
			}
		})
	}
}

func TestDecodeFirstWithCharsetKeepsConversionOptIn(t *testing.T) {
	t.Parallel()
	const reply = `<?xml version="1.0" encoding="ISO-8859-1"?>` + "<city>H\xe4me</city><bad"
	var got string
	if decoder, err := xmlwire.DecodeFirstWithCharset(strings.NewReader(reply), &got, 0, nil); decoder != nil || !errors.Is(err, wire.ErrParse) {
		t.Fatalf("unexpected nil charset policy: %v", err)
	}
	decoder, err := xmlwire.DecodeFirstWithCharset(strings.NewReader(reply), &got, 0, xmlwire.CharsetReader)
	if err != nil || decoder == nil || got != "Häme" {
		t.Fatalf("legacy reply: %q, error=%v", got, err)
	}
	if _, err = decoder.Token(); err == nil || errors.Is(err, io.EOF) {
		t.Fatalf("caller lost the malformed suffix: %v", err)
	}
}

func TestDecodeFirstWithCharsetRedactsFailures(t *testing.T) {
	t.Parallel()
	const payload = `<?xml version="1.0" encoding="peer-detail"?><item/>`
	failure := errors.New("diagnostic detail")
	for _, late := range []bool{false, true} {
		convert := func(string, io.Reader) (io.Reader, error) {
			if late {
				return iotest.ErrReader(failure), nil
			}
			return nil, failure
		}
		decoder, err := xmlwire.DecodeFirstWithCharset(bytes.NewBufferString(payload), &struct{}{}, 0, convert)
		var detail *wire.Error
		if decoder != nil || !errors.Is(err, wire.ErrParse) || !errors.As(err, &detail) || detail.Format != wire.FormatXML || detail.Err != nil {
			t.Fatalf("conversion error was not private (read=%t)", late)
		}
	}
}
