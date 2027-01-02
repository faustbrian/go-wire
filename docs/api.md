# Public API reference

[Documentation index](README.md) · [Repository entry](../README.md)

This document describes the published v3 API. Go signatures and
package comments remain authoritative; use `go doc` for locally installed
source.

## Package `wire`

### Formats

- `type Format string` identifies a supported format.
- `FormatJSON`, `FormatXML`, `FormatSOAP`, `FormatYAML`, `FormatTOML`,
  `FormatMessagePack`, `FormatCBOR`, and `FormatBSON` are explicit identifiers.
- `DetectFormat([]byte) (Format, error)` detects JSON objects/arrays or XML by
  the first significant byte. It removes whitespace and one UTF-8 BOM. SOAP is
  reported as XML.

### Errors

- `type ErrorKind string` classifies failures.
- `ErrorKindParse`, `ErrorKindValidation`, `ErrorKindUnsupported`,
  `ErrorKindEnvelope`, `ErrorKindFault`, `ErrorKindWrite`,
  `ErrorKindSizeLimit`, `ErrorKindTarget`, and `ErrorKindEncode` are stable
  classifications.
- `ErrParse`, `ErrValidation`, `ErrUnsupportedFormat`, `ErrEnvelope`, and
  `ErrSOAPFault`, `ErrWrite`, `ErrSizeLimit`, `ErrTarget`, and `ErrEncode` are
  sentinels for `errors.Is`.
- `type Error struct { Kind ErrorKind; Format Format; Op string; Err error }`
  carries structured context.
- `(*Error).Error() string` renders only the stable classification. `Format`,
  `Op`, and `Err` remain inspectable trusted diagnostics and may contain peer
  data. Version 2 uses typed fields and cause inspection instead of diagnostic text.
- `(*Error).Is(error) bool` matches the sentinel for `Kind` or an underlying
  cause.
- `(*Error).Unwrap() error` returns the underlying cause.

## Package `jsonwire`

- `DefaultMaxBytes` is 1 MiB.
- `ErrPayloadTooLarge` identifies a configured byte-limit violation.
- `DecodeOptions` contains `MaxBytes`, `DisallowUnknownFields`,
  `DisallowDuplicateNames`, `MaxNestedLevels`, `ReplaceInvalidUTF8`,
  `MaxValues`, `MaxObjectMembers`, `MaxArrayElements`, `MaxValueDepth`,
  `MaxNumberBytes`, `MaxTokens`, and `UseNumber`.
  `MaxNestedLevels` caps nested arrays and objects before assignment, with a
  root array or object at level one; zero keeps encoding/json's own limit and
  a refusal matches `wire.ErrSizeLimit`. `ReplaceInvalidUTF8` admits invalid
  UTF-8 inside strings by replacing each invalid byte with U+FFFD, as
  encoding/json does. `MaxValues` caps all values in the payload (object names
  excluded). `MaxTokens` counts each scalar, object name and opening or
  closing delimiter across the document. For example, `{"a":1}` counts as
  four tokens but two values. Spaces, commas and colons do not count.
  `MaxObjectMembers` and `MaxArrayElements` count direct members
  and elements separately for each object and array. `MaxValueDepth` counts
  steps from the root (zero) to any value, including a scalar. With a limit
  of one, `[[]]` passes and `[[0]]` fails. In contrast, both have two
  container levels for `MaxNestedLevels`.
  `MaxNumberBytes` caps the text of each number; zero disables each cap and a
  refusal matches `wire.ErrSizeLimit` before assignment. `UseNumber` decodes
  numbers in interface-typed destinations as `json.Number` with their exact
  text; typed numbers and `json.Unmarshaler` targets are unaffected.
- `EncodeOptions` contains `MaxBytes`, `Indent`, and `DisableHTMLEscaping`.
- `NormalizeOptions` contains `MaxBytes`.
- `ValidUnicode([]byte) bool` checks UTF-8 and JSON Unicode escapes in names
  and values. It rejects unpaired surrogates but accepts an explicit U+FFFD.
  Bound the bytes before calling it and still use `Validate` or a decoder
  for JSON syntax. It neither retains nor changes the input.
- `Decode([]byte, any, DecodeOptions) error` decodes exactly one value into a
  non-nil pointer.
- `DecodeReader(io.Reader, any, DecodeOptions) error` adds bounded stream
  reading.
- `DecodeReaderWithNameCheck(io.Reader, any, DecodeOptions, func(string) bool) error`
  checks decoded object names recursively before assignment. A nil check
  preserves ordinary reader behavior. A refusal matches `wire.ErrValidation`
  without quoting the name.
- `Encode(any, EncodeOptions) ([]byte, error)` emits deterministic JSON.
- `EncodeWriter(io.Writer, any, EncodeOptions) error` writes the same complete
  deterministic JSON document.
- `Normalize([]byte, NormalizeOptions) ([]byte, error)` validates and emits
  compact key-ordered JSON while preserving number lexemes.
- `Validate([]byte, DecodeOptions) error` checks that the payload is exactly one
  JSON value within the byte and structural options, without a target.
  `DisallowUnknownFields` and `UseNumber` do not apply to it.
- `Member` carries a decoded `Name` and an owned `Value` of type
  `json.RawMessage`.
- `ObjectMembers([]byte, DecodeOptions) ([]Member, error)` returns immediate
  members of one object in source order without collapsing repeated names.
  It applies Validate's input rules before returning any result. Arrays and
  other valid roots match `wire.ErrValidation`. Values keep their exact bytes
  without surrounding whitespace. Decoding options for struct fields and
  interface numbers do not apply.
- `ValidateReader(io.Reader, DecodeOptions) error` adds bounded stream reading.

## Package `xmlwire`

- `DefaultMaxBytes` is 1 MiB.
- `DefaultMaxDepth` is 1,000 nested elements and `ErrNestingTooDeep`
  identifies depth-limit violations.
- `ErrPayloadTooLarge` identifies a configured byte-limit violation.
- `DecodeOptions` contains `MaxBytes`, `MaxDepth`, `AllowNonStrict`,
  `ExpectedRoot`, and an injectable `CharsetReader`.
- `EncodeOptions` contains `MaxBytes`, `Indent`, `IncludeHeader`, and
  `Charset`. `Charset` writes UTF-8 when empty or US-ASCII, ISO-8859-1 or
  Windows-1252 under the labels `CharsetReader` accepts; the optional header
  names the selected encoding, `MaxBytes` caps the converted bytes, and a
  character the encoding cannot represent fails as `wire.ErrValidation`
  without output.
- `Decode([]byte, any, DecodeOptions) error` validates and decodes one complete
  XML document.
- `DecodeReader(io.Reader, any, DecodeOptions) error` adds bounded stream
  reading.
- `DecodeFirst(io.Reader, any, int64) (*xml.Decoder, error)` bounds the complete
  input (zero uses `DefaultMaxBytes`) but decodes just the first element using
  the strict standard decoder without charset conversion. The returned decoder
  owns the buffered suffix. It does not check the document depth, require EOF,
  or validate further content. Errors from this function omit reader and
  decoder causes. Subsequent decoder calls return standard, sensitive errors.
- `DecodeFirstWithCharset(io.Reader, any, int64, func(string, io.Reader) (io.Reader, error)) (*xml.Decoder, error)`
  borrows a standard `encoding/xml` charset callback under the same first-element
  contract. Nil retains `DecodeFirst`'s UTF-8 policy. The limit covers raw input,
  not converted bytes or callback work. The returned decoder can keep reading
  converted bytes. Initial errors omit callback details. Later decoder errors
  may contain peer data.
- `Root([]byte, DecodeOptions) (xml.Name, error)` validates a complete document
  and returns the resolved root namespace and local name.
- `Encode(any, EncodeOptions) ([]byte, error)` serializes through
  `encoding/xml`.
- `EncodeWriter(io.Writer, any, EncodeOptions) error` writes the same complete
  XML document.
- `SchemaInstanceNamespace` is the XML Schema instance namespace that owns
  `xsi:nil`.
- `Nillable[T]` holds `Present`, `Null` and `Value` for an optional nillable
  element. Decoding honors `xsi:nil` only in `SchemaInstanceNamespace`,
  rejects a nil element with child elements or non-whitespace text, and
  rejects empty content for numeric and boolean values, also behind pointers,
  unless the value type has its own XML or text unmarshaler; encoding omits an
  absent value, writes a `nil="true"` attribute in that namespace for a nil
  one, with a prefix `encoding/xml` chooses, and refuses a present non-nil
  value whose `Value` is a nil pointer or interface.
- `CharsetReader(string, io.Reader) (io.Reader, error)` converts UTF-8,
  US-ASCII, ISO-8859-1, or Windows-1252 to UTF-8 with a 1 MiB raw-input quota.
- `CharsetReaderWithLimit(string, io.Reader, int64) (io.Reader, error)` selects
  an inclusive raw-input quota; zero uses 1 MiB and negative values are invalid.
  Both helpers reject labels over 64 bytes before normalization and unsupported
  labels before reading. UTF-8 conversion can expand accepted input up to three
  times its raw size. Errors are categorical; wrapped reader causes remain
  trusted diagnostics. XML and SOAP default callbacks use their configured
  input quotas. Custom callbacks and blocking readers remain caller-owned.

## Package `soap`

### Versions and options

- `type Version string`, `Version11`, and `Version12` identify the supported
  envelope namespaces.
- `DefaultMaxBytes` is 1 MiB.
- `ErrPayloadTooLarge` identifies a configured input or output byte-limit
  violation.
- `ParseOptions` contains `MaxBytes`, `MaxDepth`, and an injectable
  `CharsetReader`. SOAP uses XML's 1,000-element default depth.
- `EncodeOptions` contains `MaxBytes` and `Indent` for typed Header and Body
  values.
- `MarshalOptions` contains `MaxBytes` for raw envelopes and faults.

### Envelopes

- `Parse([]byte, ParseOptions) (*Envelope, error)` validates an envelope.
- `ParseReader(io.Reader, ParseOptions) (*Envelope, error)` reads a bounded
  stream before validation.
- `Marshal(Version, header, body []byte) ([]byte, error)` wraps validated raw
  fragments in a deterministic envelope.
- `MarshalWithOptions(Version, header, body []byte, MarshalOptions)` adds a
  configurable output bound.
- `MarshalWriter(io.Writer, Version, header, body []byte) error` writes the same
  raw-fragment envelope.
- `MarshalWriterWithOptions(io.Writer, Version, header, body []byte,
  MarshalOptions) error` writes a bounded raw-fragment envelope.
- `Encode(Version, header, body any, EncodeOptions) ([]byte, error)` serializes
  typed Header and Body values into a complete envelope.
- `EncodeWriter(io.Writer, Version, header, body any, EncodeOptions) error`
  writes the same typed envelope.
- `Envelope.Version` is the parsed SOAP version.
- `Envelope.Fault` is non-nil for a valid fault body.
- `Envelope.RawXML()`, `HeaderXML()`, and `BodyXML()` return defensive copies.
  `RawXML` preserves original input bytes; sections and `Fault.Raw`/`Detail`
  retain lexical UTF-8 XML after charset conversion, without re-encoding markup
  or adding inherited namespace declarations. Custom converter output and work
  remain caller-owned; `MaxBytes` limits supplied raw input.
- `Envelope.DecodeBody(any) error` decodes exactly one body child with inherited
  namespace bindings.

### Faults

- `FaultReason` contains a SOAP 1.2 `Language` and `Text` pair.
- `Fault` contains `Version`, `Code`, `Subcodes`, `Reason`, `Reasons`, `Actor`,
  `Node`, `Role`, `Detail`, and `Raw`.
- `FaultError` carries a `Fault`, renders a categorical message, and unwraps to the
  shared SOAP fault classification.
- `(*FaultError).Error() string` renders `soap fault`; code and reason remain
  available through the structured `Fault` field.
- `(*FaultError).Unwrap() error` exposes a `wire.Error` classified as
  `wire.ErrSOAPFault`.
- `MarshalFault(Fault) ([]byte, error)` validates and emits a complete SOAP
  fault envelope.
- `MarshalFaultWithOptions(Fault, MarshalOptions) ([]byte, error)` adds a
  configurable output bound.
- `MarshalFaultWriter(io.Writer, Fault) error` writes the same complete fault
  envelope.
- `MarshalFaultWriterWithOptions(io.Writer, Fault, MarshalOptions) error`
  writes a bounded fault envelope.

## Package `yamlwire`

- `DefaultMaxBytes` is 1 MiB and `ErrPayloadTooLarge` identifies byte-limit
  failures.
- `DecodeOptions` contains `MaxBytes`, `MaxDepth`, `MaxAliases`,
  `DisallowUnknownFields`, `AllowDuplicateKeys`, `AllowMultipleDocuments`,
  `DisallowAliases`, and `DisallowMergeKeys`.
- `AllowMultipleDocuments` requires a pointer to a slice; the default requires
  exactly one document.
- `EncodeOptions` contains `MaxBytes`, `Indent`, and
  `DefaultSequenceIndent`.
- `Decode`, `DecodeReader`, `Encode`, and `EncodeWriter` provide bounded
  bidirectional YAML processing.

## Package `tomlwire`

- `DefaultMaxBytes` is 1 MiB and `ErrPayloadTooLarge` identifies byte-limit
  failures.
- `DecodeOptions` contains `MaxBytes` and `DisallowUnknownFields`.
- `EncodeOptions` controls `MaxBytes`; `Indent` accepts spaces or tabs for
  nested TOML keys.
- `Decode`, `DecodeReader`, `Encode`, and `EncodeWriter` process one complete
  TOML document with native datetime and checked numeric conversion.

## Package `msgpackwire`

- `DefaultMaxBytes` is 1 MiB and `ErrPayloadTooLarge` identifies byte-limit
  failures.
- `DefaultMaxNestedLevels` is 32, `DefaultMaxArrayElements` is 131,072, and
  `DefaultMaxMapPairs` is 65,536.
- `DefaultMaxTotalValues` is 262,144 and `DefaultMaxKeyComparisonWork` is
  8,388,608 conservative examined-byte/value units, not a CPU or heap quota.
- `DecodeOptions` contains `MaxBytes`, `MaxNestedLevels`, `MaxArrayElements`,
  `MaxMapPairs`, `MaxTotalValues`, `MaxKeyComparisonWork`,
  `AllowDuplicateKeys`, `DisallowUnknownFields`, and `NormalizeNumericWidths`.
  Zero limits select the exported safe defaults. Aggregate values include
  every container, scalar, key and value; key work includes supported
  expanded array-key preparation. Duplicate-key opt-in skips comparison
  reservations but retains total-value admission.
- `EncodeOptions` contains `MaxBytes`, `CompactIntegers`, `CompactFloats`, and
  `StructAsArray`. Map keys are always sorted for deterministic output.
- `Decode`, `DecodeReader`, `Encode`, and `EncodeWriter` process exactly one
  MessagePack object.
- Untyped maps require string keys. Typed maps can declare other comparable
  key types. The standard timestamp extension is supported; unknown extension
  IDs are rejected.

## Package `cborwire`

- `DefaultMaxBytes` is 1 MiB and `ErrPayloadTooLarge` identifies byte-limit
  failures.
- `DeterministicProfile` selects `Canonical`, `CoreDeterministic`, or
  `CTAP2Deterministic` output.
- `DecodeOptions` contains `MaxBytes`, `MaxNestedLevels`, `MaxArrayElements`,
  `MaxMapPairs`, `DisallowUnknownFields`, `AllowTags`, and
  `AllowIndefiniteLength`.
- `EncodeOptions` contains `MaxBytes`, `Profile`, `AllowTags`, and `TimeTag`.
- `Decode`, `DecodeReader`, `Encode`, and `EncodeWriter` process exactly one
  CBOR data item. Duplicate keys are always rejected.

## Package `bsonwire`

Version 2 raw validation permits at most 100 nested
documents, arrays, or CodeWithScope scope documents below the root (depth zero),
even with duplicate-key opt-in. Array indices must be consecutive from zero;
malformed nested structure fails before decoder callbacks. `DefaultMaxNestedLevels`
identifies this fixed raw-validation limit. Encoders validate serialized output
after codec work; this is not a pre-encoding allocation or callback-work bound.

- `DefaultMaxBytes` is 1 MiB and `ErrPayloadTooLarge` identifies byte-limit
  failures.
- `A`, `D`, `E`, `M`, `Raw`, `RawArray`, `RawValue`, `ObjectID`, `DateTime`,
  `Decimal128`, `Binary`, `Regex`, `Timestamp`, `JavaScript`, `CodeWithScope`,
  `MinKey`, `MaxKey`, `Undefined`, `DBPointer`, and `Symbol` alias official
  MongoDB BSON types.
- `DecodeOptions` contains `MaxBytes`, `AllowDuplicateKeys`,
  `ObjectIDAsHexString`, and `AllowTruncatingDoubles`.
- `EncodeOptions` contains `MaxBytes`, `AllowDuplicateKeys`,
  `MinimizeIntegerWidth`, and `UseJSONStructTags`.
- `Decode`, `DecodeReader`, `Encode`, and `EncodeWriter` process complete BSON
  documents only. Duplicate keys are rejected recursively by default.

## Compatibility note

These symbols are stable at v1. Exported names,
signatures, default limits, error classifications, wire output, and documented
normalization behavior are SemVer-governed.

Choose the next guide in the [documentation index](README.md)
or return to the [repository entry](../README.md) for installation and ownership.
