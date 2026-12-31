package xmlwire_test

import (
	"bytes"
	"encoding/xml"
	"errors"
	"io"
	"strings"
	"testing"
	"testing/iotest"

	wire "github.com/faustbrian/go-wire/v3"
	"github.com/faustbrian/go-wire/v3/xmlwire"
)

func TestDecodeFirstLeavesTheSuffixWithTheCaller(t *testing.T) {
	t.Parallel()

	const element = `<v:Shipment xmlns:v="urn:vendor"><v:ID>7</v:ID></v:Shipment>`
	const suffix = " \t<!--ok-->text<second/>"
	input := strings.NewReader(element + suffix)
	var got shipment
	decoder, err := xmlwire.DecodeFirst(input, &got, int64(input.Len()))
	if err != nil || got.ID != 7 || got.XMLName.Space != "urn:vendor" || decoder.InputOffset() != int64(len(element)) {
		t.Fatalf("first shipment = %+v, error = %v", got, err)
	}
	token, err := decoder.Token()
	if data, ok := token.(xml.CharData); !ok || string(data) != " \t" || err != nil {
		t.Fatalf("first suffix token = %T, error = %v", token, err)
	}
	var second struct{ XMLName xml.Name }
	if err = decoder.Decode(&second); err != nil || second.XMLName.Local != "second" {
		t.Fatalf("second element = %v, error = %v", second.XMLName, err)
	}
	if err = decoder.Decode(&second); !errors.Is(err, io.EOF) {
		t.Fatalf("end of suffix = %v", err)
	}
}

func TestDecodeFirstAllowsDifferentEndChecks(t *testing.T) {
	t.Parallel()

	const payload = "<first/><!--suffix-->"
	decode := func() *xml.Decoder {
		t.Helper()
		d, err := xmlwire.DecodeFirst(strings.NewReader(payload), &struct{}{}, 0)
		if err != nil {
			t.Fatalf("first: %v", err)
		}
		return d
	}
	token, err := decode().Token()
	if comment, ok := token.(xml.Comment); !ok || string(comment) != "suffix" || err != nil {
		t.Fatalf("first trailing token=%T, error=%v", token, err)
	}
	if err = decode().Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		t.Fatalf("second decode after comment: %v", err)
	}
}

func TestDecodeFirstDoesNotScanAWholeDocument(t *testing.T) {
	t.Parallel()

	const start = "<first/>"
	for _, suffix := range []string{"<second/>", "<broken", "plain text", "<!--comment-->", "<?vendor tail?>"} {
		var got struct{ XMLName xml.Name }
		decoder, err := xmlwire.DecodeFirst(strings.NewReader(start+suffix), &got, 0)
		if err != nil || got.XMLName.Local != "first" || decoder.InputOffset() != int64(len(start)) {
			t.Fatalf("first element with suffix %q: %v", suffix, err)
		}
		if !decoder.Strict || decoder.CharsetReader != nil {
			t.Fatal("unexpected decoder policy")
		}
	}
	nested := strings.Repeat("<a>", xmlwire.DefaultMaxDepth+1) + strings.Repeat("</a>", xmlwire.DefaultMaxDepth+1)
	if _, err := xmlwire.DecodeFirst(strings.NewReader(nested), &struct{}{}, 0); err != nil {
		t.Fatalf("unexpected whole-document depth policy: %v", err)
	}
}

func TestDecodeFirstBoundsTheCompleteBorrowedReader(t *testing.T) {
	t.Parallel()

	const document = "<ok>new</ok>"
	var accepted string
	if decoder, err := xmlwire.DecodeFirst(strings.NewReader(document), &accepted, int64(len(document))+1); err != nil || decoder == nil || accepted != "new" {
		t.Fatalf("one byte below limit: target=%q error=%v", accepted, err)
	}

	reader := strings.NewReader(document + "excess")
	got := "unchanged"
	decoder, err := xmlwire.DecodeFirst(reader, &got, int64(len(document)))
	if decoder != nil || !errors.Is(err, wire.ErrSizeLimit) || !errors.Is(err, xmlwire.ErrPayloadTooLarge) || got != "unchanged" || reader.Len() != 5 {
		t.Fatalf("over limit: %v, remaining=%d, target=%q", err, reader.Len(), got)
	}
}

func TestDecodeFirstRejectsReadErrorsBeforeAssignment(t *testing.T) {
	t.Parallel()

	failure := errors.New("reader detail")
	for _, sameRead := range []bool{false, true} {
		input := io.MultiReader(strings.NewReader("<ok>new</ok>"), iotest.ErrReader(failure))
		if sameRead {
			input = iotest.DataErrReader(input)
		}
		got := "unchanged"
		decoder, err := xmlwire.DecodeFirst(input, &got, 0)
		if decoder != nil || !errors.Is(err, wire.ErrParse) || got != "unchanged" || errors.Is(err, failure) {
			t.Fatalf("failed read admitted or disclosed (same read: %t)", sameRead)
		}
	}
}

func TestDecodeFirstClassifiesFailuresWithoutPeerText(t *testing.T) {
	t.Parallel()

	var nilTarget *shipment
	for _, tc := range []struct {
		name   string
		input  io.Reader
		target any
		limit  int64
		want   error
	}{
		{"reader", nil, &shipment{}, 0, wire.ErrValidation},
		{"limit", strings.NewReader("<ok/>"), &shipment{}, -1, wire.ErrValidation},
		{"target", strings.NewReader("<ok/>"), nilTarget, 0, wire.ErrTarget},
		{"no root", strings.NewReader(" "), &shipment{}, 0, wire.ErrParse},
		{"mismatched element", strings.NewReader("<peerDetail>"), &shipment{}, 0, wire.ErrValidation},
		{"mismatched close", strings.NewReader("<item></peerDetail>"), &struct{}{}, 0, wire.ErrParse},
		{"unknown encoding", strings.NewReader(`<?xml version="1.0" encoding="ISO-8859-1"?><item/>`), &struct{}{}, 0, wire.ErrParse},
		{"oversized default", bytes.NewReader(bytes.Repeat([]byte{'a'}, int(xmlwire.DefaultMaxBytes)+1)), &struct{}{}, 0, wire.ErrSizeLimit},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			d, err := xmlwire.DecodeFirst(tc.input, tc.target, tc.limit)
			var detail *wire.Error
			if d != nil || !errors.Is(err, tc.want) || !errors.As(err, &detail) || detail.Format != wire.FormatXML {
				t.Fatalf("error = %v, want %v", err, tc.want)
			}
			for cause := err; cause != nil; cause = errors.Unwrap(cause) {
				if strings.Contains(cause.Error(), "peerDetail") {
					t.Fatal("diagnostic disclosed element")
				}
			}
		})
	}
}
