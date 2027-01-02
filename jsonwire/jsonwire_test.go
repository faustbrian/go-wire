package jsonwire_test

import (
	"bytes"
	"encoding/json"
	"errors"
	"math"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/faustbrian/go-wire/v3"
	"github.com/faustbrian/go-wire/v3/jsonwire"
)

type message struct {
	ID    int    `json:"id"`
	Label string `json:"label"`
}

func TestDecodeFixture(t *testing.T) {
	t.Parallel()

	payload := readFixture(t, "valid.json")
	var got message

	if err := jsonwire.Decode(payload, &got, jsonwire.DecodeOptions{}); err != nil {
		t.Fatalf("Decode() error = %v", err)
	}
	if got != (message{ID: 42, Label: "carrier"}) {
		t.Fatalf("Decode() = %#v", got)
	}
}

func TestDecodeReaderRejectsUnknownFieldsWhenRequested(t *testing.T) {
	t.Parallel()

	var got message
	err := jsonwire.DecodeReader(
		strings.NewReader(`{"id":42,"label":"carrier","vendor_code":"x"}`),
		&got,
		jsonwire.DecodeOptions{DisallowUnknownFields: true},
	)

	assertKind(t, err, wire.ErrValidation)
}

func TestDecodeRejectsMalformedAndTrailingValues(t *testing.T) {
	t.Parallel()

	for _, name := range []string{"malformed.json", "trailing.json"} {
		var got message
		err := jsonwire.Decode(readFixture(t, name), &got, jsonwire.DecodeOptions{})
		assertKind(t, err, wire.ErrParse)
	}

	var got message
	err := jsonwire.Decode([]byte(`{"id":42} {"id":43}`), &got, jsonwire.DecodeOptions{})
	var wireErr *wire.Error
	if !errors.As(err, &wireErr) || wireErr.Err == nil || wireErr.Err.Error() != "multiple JSON values" {
		t.Fatalf("Decode() trailing value error = %#v", err)
	}
}

func TestDecodeCanRejectDuplicateObjectNamesBeforeMutation(t *testing.T) {
	t.Parallel()

	target := map[string]any{"unchanged": true}
	err := jsonwire.Decode(
		[]byte(`{"outer":{"token":"first","token":"second"}}`),
		&target,
		jsonwire.DecodeOptions{DisallowDuplicateNames: true},
	)
	assertKind(t, err, wire.ErrValidation)
	if len(target) != 1 || target["unchanged"] != true {
		t.Fatalf("Decode() mutated target = %#v", target)
	}

	if err := jsonwire.Decode(
		[]byte(`{"token":"first","token":"second"}`),
		&target,
		jsonwire.DecodeOptions{},
	); err != nil {
		t.Fatalf("Decode(default duplicate policy) error = %v", err)
	}
}

func TestDuplicateNameValidationDefinesEveryJSONShape(t *testing.T) {
	t.Parallel()

	for _, payload := range []string{
		`1`,
		`[1,{"name":"value"}]`,
	} {
		var target any
		if err := jsonwire.Decode([]byte(payload), &target, jsonwire.DecodeOptions{DisallowDuplicateNames: true}); err != nil {
			t.Errorf("Decode(%s) error = %v", payload, err)
		}
	}

	for _, payload := range []string{
		``,
		`{"`,
		`{"name":1`,
		`[1`,
		`[{"name":}]`,
		`{}[]`,
	} {
		var target any
		assertKind(t, jsonwire.Decode([]byte(payload), &target, jsonwire.DecodeOptions{DisallowDuplicateNames: true}), wire.ErrParse)
	}
}

func TestDecodeRejectsInvalidUTF8InsteadOfReplacingIt(t *testing.T) {
	t.Parallel()

	payload := []byte{'{', '"', 'v', 'a', 'l', 'u', 'e', '"', ':', '"', 0xff, '"', '}'}
	var target map[string]string
	assertKind(t, jsonwire.Decode(payload, &target, jsonwire.DecodeOptions{}), wire.ErrParse)
	if len(target) != 0 {
		t.Fatalf("Decode() mutated target = %#v", target)
	}
	_, err := jsonwire.Normalize(payload, jsonwire.NormalizeOptions{})
	assertKind(t, err, wire.ErrParse)
}

func TestDecodeRejectsInvalidTargetAndOptions(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		target  any
		options jsonwire.DecodeOptions
		kind    error
	}{
		{name: "nil target", target: nil, kind: wire.ErrTarget},
		{name: "non-pointer target", target: message{}, kind: wire.ErrTarget},
		{name: "negative limit", target: &message{}, options: jsonwire.DecodeOptions{MaxBytes: -1}, kind: wire.ErrValidation},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			err := jsonwire.Decode([]byte(`{"id":42}`), tt.target, tt.options)
			assertKind(t, err, tt.kind)
		})
	}
}

func TestDecodeReaderEnforcesSizeLimitAndReportsReadFailures(t *testing.T) {
	t.Parallel()

	var got message
	payload := `{"id":42}`
	err := jsonwire.DecodeReader(strings.NewReader(payload), &got, jsonwire.DecodeOptions{MaxBytes: 4})
	if !errors.Is(err, jsonwire.ErrPayloadTooLarge) {
		t.Fatalf("DecodeReader() error = %v, want payload too large", err)
	}
	assertKind(t, err, wire.ErrSizeLimit)

	err = jsonwire.DecodeReader(failingReader{}, &got, jsonwire.DecodeOptions{})
	assertKind(t, err, wire.ErrParse)

	err = jsonwire.DecodeReader(nil, &got, jsonwire.DecodeOptions{})
	assertKind(t, err, wire.ErrValidation)

	err = jsonwire.DecodeReader(strings.NewReader(payload), &got, jsonwire.DecodeOptions{MaxBytes: int64(len(payload))})
	if err != nil {
		t.Fatalf("DecodeReader() with exact limit error = %v", err)
	}
	err = jsonwire.DecodeReader(strings.NewReader(payload), &got, jsonwire.DecodeOptions{MaxBytes: math.MaxInt64})
	if err != nil {
		t.Fatalf("DecodeReader() with maximum limit error = %v", err)
	}
}

func TestEncodeIsDeterministicAndConfigurable(t *testing.T) {
	t.Parallel()

	value := map[string]string{"z": "<unsafe>", "a": "first"}

	got, err := jsonwire.Encode(value, jsonwire.EncodeOptions{})
	if err != nil {
		t.Fatalf("Encode() error = %v", err)
	}
	if want := `{"a":"first","z":"\u003cunsafe\u003e"}`; string(got) != want {
		t.Fatalf("Encode() = %q, want %q", got, want)
	}

	got, err = jsonwire.Encode(value, jsonwire.EncodeOptions{Indent: "  ", DisableHTMLEscaping: true})
	if err != nil {
		t.Fatalf("Encode() configured error = %v", err)
	}
	if want := "{\n  \"a\": \"first\",\n  \"z\": \"<unsafe>\"\n}"; string(got) != want {
		t.Fatalf("Encode() configured = %q, want %q", got, want)
	}
}

func TestEncodeClassifiesUnsupportedValues(t *testing.T) {
	t.Parallel()
	cyclic := map[string]any{}
	cyclic["self"] = cyclic
	_, err := jsonwire.Encode(cyclic, jsonwire.EncodeOptions{})
	assertKind(t, err, wire.ErrValidation)

	for _, options := range []jsonwire.EncodeOptions{
		{},
		{Indent: "  "},
		{DisableHTMLEscaping: true},
	} {
		_, err := jsonwire.Encode(make(chan int), options)
		assertKind(t, err, wire.ErrValidation)
	}
}

func TestEncodeWriterWritesDeterministicJSON(t *testing.T) {
	t.Parallel()

	var output bytes.Buffer
	err := jsonwire.EncodeWriter(&output, map[string]int{"z": 2, "a": 1}, jsonwire.EncodeOptions{})
	if err != nil {
		t.Fatalf("EncodeWriter() error = %v", err)
	}
	if got, want := output.String(), `{"a":1,"z":2}`; got != want {
		t.Fatalf("EncodeWriter() = %q, want %q", got, want)
	}
}

func TestEncodeWriterClassifiesWriterFailures(t *testing.T) {
	t.Parallel()

	for _, writer := range []interface{ Write([]byte) (int, error) }{errorWriter{}, shortWriter{}} {
		err := jsonwire.EncodeWriter(writer, message{ID: 42}, jsonwire.EncodeOptions{})
		assertKind(t, err, wire.ErrWrite)
	}
	assertKind(t, jsonwire.EncodeWriter(nil, message{}, jsonwire.EncodeOptions{}), wire.ErrValidation)
	assertKind(t, jsonwire.EncodeWriter(&bytes.Buffer{}, make(chan int), jsonwire.EncodeOptions{}), wire.ErrValidation)
}

func TestNormalizeMakesVendorJSONCanonical(t *testing.T) {
	t.Parallel()

	payload := append([]byte{0xef, 0xbb, 0xbf}, []byte("  { \"z\" : 1.20, \"a\": [ true ] } \n")...)
	got, err := jsonwire.Normalize(payload, jsonwire.NormalizeOptions{})
	if err != nil {
		t.Fatalf("Normalize() error = %v", err)
	}
	if want := `{"a":[true],"z":1.20}`; string(got) != want {
		t.Fatalf("Normalize() = %q, want %q", got, want)
	}
}

func TestNormalizeAcceptsExactSizeLimit(t *testing.T) {
	t.Parallel()

	payload := []byte(`{"id":42}`)
	got, err := jsonwire.Normalize(payload, jsonwire.NormalizeOptions{MaxBytes: int64(len(payload))})
	if err != nil || !bytes.Equal(got, payload) {
		t.Fatalf("Normalize() exact limit = %q, %v", got, err)
	}
}

func TestNormalizeRejectsInvalidPayloadAndOptions(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		payload []byte
		options jsonwire.NormalizeOptions
	}{
		{payload: []byte(`{"broken":}`)},
		{payload: []byte(`{} {}`)},
		{payload: []byte(`{"large":true}`), options: jsonwire.NormalizeOptions{MaxBytes: 3}},
		{payload: []byte(`{}`), options: jsonwire.NormalizeOptions{MaxBytes: -1}},
	} {
		_, err := jsonwire.Normalize(tc.payload, tc.options)
		if err == nil {
			t.Fatal("Normalize() error = nil")
		}
	}
}

// FuzzDecode exercises arbitrary jsonwire bytes with a 64 KiB admission quota,
// including malformed/trailing and format-policy seeds; it is not conformance proof.
func FuzzDecode(f *testing.F) {
	f.Add([]byte(`{"id":42,"label":"carrier"}`))
	f.Add(readFixture(f, "malformed.json"))
	f.Add([]byte{'{', '"', 'v', '"', ':', '"', 0xff, '"', '}'})
	f.Add([]byte("{\"v\":\"\xed\xa0\x80\xc0\x80\xe2\x82\"}"))
	f.Add([]byte(`{"n":1e400}`))
	f.Add([]byte(`"\ud83d\ude80"`))
	f.Add([]byte(`"\udfff"`))
	f.Add([]byte(`"\\uD800"`))
	f.Add([]byte(`"\uD800\uDc`))
	f.Add([]byte(`[[1,2],[null,true]]`))
	f.Add([]byte(`{"a":[0,1,2]}`))
	f.Add([]byte(`[[[[]]]]`))
	f.Add([]byte(`[[[0]]]`))
	f.Add([]byte{})
	f.Add([]byte(" \t\r\n"))
	f.Add([]byte("\xef\xbb\xbf{\"bom\":true}"))
	f.Add([]byte(`{"duplicate":1,"duplicate":2}`))
	f.Add([]byte(`{"number":01}`))
	f.Add([]byte(`{}[]`))
	f.Add([]byte(strings.Repeat("[", 10_001) + "0" + strings.Repeat("]", 10_001)))

	f.Fuzz(func(t *testing.T, payload []byte) {
		validUnicode := jsonwire.ValidUnicode(payload)
		var target any
		_ = jsonwire.Decode(payload, &target, jsonwire.DecodeOptions{MaxBytes: 64 << 10})
		_ = jsonwire.Decode(payload, &target, jsonwire.DecodeOptions{
			MaxBytes:               64 << 10,
			DisallowDuplicateNames: true,
		})
		_ = jsonwire.Decode(payload, &target, jsonwire.DecodeOptions{
			MaxBytes: 64 << 10, DisallowDuplicateNames: true, MaxNestedLevels: 64,
		})
		// Validation accepts exactly what exact-number decoding accepts.
		var exact any
		decodeErr := jsonwire.Decode(payload, &exact, jsonwire.DecodeOptions{MaxBytes: 64 << 10, UseNumber: true})
		if validateErr := jsonwire.Validate(payload, jsonwire.DecodeOptions{MaxBytes: 64 << 10}); (validateErr == nil) != (decodeErr == nil) {
			t.Fatalf("Validate = %v but Decode(UseNumber) = %v", validateErr, decodeErr)
		}
		// Budgets refuse exactly the payloads an independent tree count exceeds.
		// Duplicate names merge in the tree, so only distinct-name payloads apply.
		budgets := jsonwire.DecodeOptions{
			MaxBytes: 64 << 10, MaxValues: 8, MaxObjectMembers: 3, MaxNumberBytes: 6,
			MaxArrayElements: 2, MaxValueDepth: 3, MaxTokens: 12,
		}
		if decodeErr == nil && jsonwire.Validate(payload, jsonwire.DecodeOptions{MaxBytes: 64 << 10, DisallowDuplicateNames: true}) == nil {
			var got jsonMeasures
			got.visit(exact, 0)
			within := got.values <= budgets.MaxValues && got.members <= budgets.MaxObjectMembers &&
				got.numberBytes <= budgets.MaxNumberBytes && got.elements <= budgets.MaxArrayElements &&
				got.depth <= budgets.MaxValueDepth && got.tokens <= budgets.MaxTokens
			if err := jsonwire.Validate(payload, budgets); (err == nil) != within {
				t.Fatalf("Validate(budgets) = %v for %+v", err, got)
			}
		}
		// Replacement must decode exactly what encoding/json decodes whenever
		// encoding/json accepts the payload.
		var want any
		if json.Unmarshal(payload, &want) != nil || len(payload) > 64<<10 {
			return
		}
		// In a single JSON string without an explicit U+FFFD, its presence
		// after decoding means encoding/json repaired malformed Unicode.
		if s, ok := want.(string); ok {
			explicitReplacement := bytes.Contains(payload, []byte("\uFFFD")) || bytes.Contains(bytes.ToLower(payload), []byte(`\ufffd`))
			if !explicitReplacement && validUnicode == strings.ContainsRune(s, '\uFFFD') {
				t.Fatalf("ValidUnicode = %t, json.Unmarshal decoded %q", validUnicode, s)
			}
		}
		var got any
		if err := jsonwire.Decode(payload, &got, jsonwire.DecodeOptions{
			MaxBytes: 64 << 10, ReplaceInvalidUTF8: true,
		}); err != nil || !reflect.DeepEqual(got, want) {
			t.Fatalf("Decode(ReplaceInvalidUTF8) = %#v, %v; json.Unmarshal = %#v", got, err, want)
		}
	})
}

// jsonMeasures collects independent budget measurements from the decoded tree.
type jsonMeasures struct {
	values, members, numberBytes, elements, depth, tokens int
}

func (m *jsonMeasures) visit(value any, depth int) {
	m.values++
	m.tokens++
	m.depth = max(m.depth, depth)
	switch value := value.(type) {
	case map[string]any:
		m.tokens += 1 + len(value) // Closing brace and one token per decoded name.
		m.members = max(m.members, len(value))
		for _, child := range value {
			m.visit(child, depth+1)
		}
	case []any:
		m.tokens++ // Closing bracket.
		m.elements = max(m.elements, len(value))
		for _, child := range value {
			m.visit(child, depth+1)
		}
	case json.Number:
		m.numberBytes = max(m.numberBytes, len(value))
	}
}

// BenchmarkDecode buffers and decodes the fixed JSON message fixture using default
// duplicate compatibility; fixture IO and message construction are outside b.Loop.
func BenchmarkDecode(b *testing.B) {
	payload := readFixture(b, "valid.json")
	b.ReportAllocs()

	for b.Loop() {
		var target message
		if err := jsonwire.Decode(payload, &target, jsonwire.DecodeOptions{}); err != nil {
			b.Fatal(err)
		}
	}
}

// BenchmarkEncode includes graph admission and default-budget encoding of one
// fixed typed value; construction is outside b.Loop, with no external IO measured.
func BenchmarkEncode(b *testing.B) {
	value := message{ID: 42, Label: "carrier"}
	b.ReportAllocs()

	for b.Loop() {
		if _, err := jsonwire.Encode(value, jsonwire.EncodeOptions{}); err != nil {
			b.Fatal(err)
		}
	}
}

func readFixture(tb testing.TB, name string) []byte {
	tb.Helper()

	payload, err := os.ReadFile(filepath.Join("testdata", name))
	if err != nil {
		tb.Fatal(err)
	}

	return payload
}

func assertKind(t *testing.T, err, target error) {
	t.Helper()
	if !errors.Is(err, target) {
		t.Fatalf("error = %v, want errors.Is(_, %v)", err, target)
	}

	var wireErr *wire.Error
	if !errors.As(err, &wireErr) || wireErr.Format != wire.FormatJSON {
		t.Fatalf("error = %#v, want JSON *wire.Error", err)
	}
}

type failingReader struct{}

func (failingReader) Read([]byte) (int, error) {
	return 0, errors.New("vendor stream failed")
}

type errorWriter struct{}

func (errorWriter) Write([]byte) (int, error) {
	return 0, errors.New("vendor stream failed")
}

type shortWriter struct{}

func (shortWriter) Write(payload []byte) (int, error) {
	return len(payload) - 1, nil
}

func TestNormalizeDoesNotMutateInput(t *testing.T) {
	t.Parallel()

	payload := []byte(" \t{\"ok\":true}\n")
	original := bytes.Clone(payload)
	if _, err := jsonwire.Normalize(payload, jsonwire.NormalizeOptions{}); err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(payload, original) {
		t.Fatalf("Normalize() mutated input: %q", payload)
	}
}
