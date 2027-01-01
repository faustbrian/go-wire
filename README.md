# wire

[![CI](https://github.com/faustbrian/go-wire/actions/workflows/ci.yml/badge.svg?branch=main)](https://github.com/faustbrian/go-wire/actions/workflows/ci.yml)
[![CodeQL](https://img.shields.io/badge/CodeQL-required-blue)](https://github.com/faustbrian/go-wire/actions/workflows/ci.yml)
[![Go Reference](https://pkg.go.dev/badge/github.com/faustbrian/go-wire/v3.svg)](https://pkg.go.dev/github.com/faustbrian/go-wire/v3)
[![Release](https://img.shields.io/github/v/release/faustbrian/go-wire?sort=semver)](https://github.com/faustbrian/go-wire/releases)
[![Go](https://img.shields.io/badge/go-1.27.0-00ADD8?logo=go)](https://go.dev/)
[![License](https://img.shields.io/badge/license-MIT-blue.svg)](LICENSE)

`wire` provides explicit, auditable JSON, XML, SOAP, YAML, TOML,
MessagePack, CBOR, and BSON interoperability boundaries with bounded read and
write APIs.

## Status

The latest published stable release is v3.5.0, using
`github.com/faustbrian/go-wire/v3` for the v3 MessagePack admission and
projection contract. Version 2 remains available for consumers not migrating,
but does not include those narrowed controls. See the
[versioned threat model](docs/security-threat-model-v1.md) before adoption.

Version 3.3.0 adds two optional limits for JSON. Set `MaxArrayElements`
to cap each array separately and `MaxValueDepth` to count steps from the
root to any value. Zero leaves each limit off.

Version 3.2.1 works with stable YAML v4 and preserves multiline content
in compact mappings. The stable parser treats an omitted mapping key
as null. Validate required names when you load application configuration.

## Requirements

- Go 1.27.0 or later

## Installation

```sh
go get github.com/faustbrian/go-wire/v3@v3.5.0
```

Import format packages explicitly, such as
`github.com/faustbrian/go-wire/v3/jsonwire` or
`github.com/faustbrian/go-wire/v3/soap`. Keep imports within the selected major.

## Quickstart

```go
var response struct {
    Status string `json:"status"`
}

err := jsonwire.DecodeReader(
    strings.NewReader(`{"status":"ok"}`),
    &response,
    jsonwire.DecodeOptions{DisallowUnknownFields: true},
)
if err != nil {
    return err
}
```

Use `jsonwire.DecodeReaderWithNameCheck` when a protocol restricts member
names beyond Go's case-insensitive struct matching. The predicate sees decoded
names in nested objects, including those inside arrays, before assignment.
Keep duplicate detection enabled separately when the protocol requires it.

Each format exposes explicit options and limits. See the
[quickstart](docs/quickstart.md) for XML namespace validation, SOAP envelopes,
and binary-format examples.

JSON decoding rejects invalid UTF-8 by default. For third-party payloads that
cannot meet RFC 8259, `DecodeOptions.ReplaceInvalidUTF8` reproduces
encoding/json's U+FFFD replacement in decoded strings, while raw-message and
`json.Unmarshaler` targets still receive the original bytes, and
`MaxNestedLevels` bounds nesting before assignment; see the
[cookbook](docs/cookbook.md).

## Package Guarantees

- bounded decode and encode paths for every supported format
- explicit format packages instead of a lossy universal codec
- deterministic output where the format and selected mode permit it
- stable error classification and strict defaults
- documented charset, depth, collection, extension, and data-shape limits
- no HTTP policy, WSDL, schema engine, persistence, or application mapping

The [format matrix](docs/formats.md) is authoritative for supported and
intentionally unsupported behavior. Observable choices at specification and
codec seams are recorded in the
[specification decision register](docs/specification-decisions.md).

## Documentation

Start with the [documentation index](docs/README.md), [quickstart](docs/quickstart.md),
[adoption guide](docs/adoption.md), and [API reference](docs/api.md). Review
[dependencies](docs/dependencies.md), [evidence](docs/evidence.md), and
[hardening](docs/hardening.md) before processing hostile input. Normative
source pins and the conformance update process live in
[specification/README.md](specification/README.md).

AI tools can use [llms.txt](llms.txt) and [llms-full.txt](llms-full.txt).
Support guidance is in [SUPPORT.md](SUPPORT.md), and release history is
maintained in [CHANGELOG.md](CHANGELOG.md).

## Development

Start with `go test ./...` for ordinary source work, then run
`scripts/check.sh` for the same checks CI runs. See
[contributor guidance](CONTRIBUTING.md#verification) for focused format fuzzing
and selected compatibility, race, integration and release checks.

## Contributing

Read [CONTRIBUTING.md](CONTRIBUTING.md) and follow the
[code of conduct](CODE_OF_CONDUCT.md). Format-specific behavior and
interoperability tradeoffs must be documented explicitly.

## Security

Report vulnerabilities privately according to [SECURITY.md](SECURITY.md).
Review [docs/security.md](docs/security.md) before decoding untrusted payloads.

## License

`wire` is available under the [MIT License](LICENSE). Attribution and
third-party policy are recorded in [NOTICE](NOTICE) and
[THIRD_PARTY_NOTICES.md](THIRD_PARTY_NOTICES.md).

## Documentation navigation

[Complete documentation map](docs/README.md#complete-documentation-map) · [Current source package map](docs/package-map.md)
