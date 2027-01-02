# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

### Added

- `jsonwire.ValidUnicode` checks bounded JSON bytes for invalid UTF-8 and
  unpaired surrogate escapes before decoding. Existing decoders are unchanged.

## [3.8.0] - 2027-01-01

### Added

- `jsonwire.DecodeOptions.MaxTokens` limits the total number of JSON tokens
  before assignment. It counts object names and closing delimiters as well
  as values. The default leaves existing readers unchanged.

## [3.7.1] - 2027-01-01

### Fixed

- Avoid decoding nested tokens just to read raw JSON object members when
  no structural budget or duplicate check is enabled. Full syntax and
  nesting checks still run before returning members.

## [3.7.0] - 2027-01-01

### Added

- Read a complete JSON object with `jsonwire.ObjectMembers`. Each member
  keeps its decoded name and raw value, including repeated names in order.

## [3.6.0] - 2027-01-01

### Added

- Check decoded JSON object names at every depth before assigning a reader
  payload with `jsonwire.DecodeReaderWithNameCheck`.

## [3.5.0] - 2026-12-31

### Added

- Pass a charset converter to `xmlwire.DecodeFirstWithCharset` when reading
  one XML element. The existing `DecodeFirst` still requires UTF-8.

## [3.4.0] - 2026-12-31

### Added

- Use `xmlwire.DecodeFirst` for bounded replies whose protocol decides what
  can follow the first XML element. The existing document readers still
  validate a single root and check nesting before decoding.

## [3.3.0] - 2026-12-28

### Added

- Bound each JSON array with `jsonwire.DecodeOptions.MaxArrayElements` and
  the depth of any value with `MaxValueDepth`. Both limits are optional.
  Decoding and validation enforce them before assigning to a target.

## [3.2.1] - 2026-12-27

### Changed

- Use the stable YAML v4 loader limits so clients selecting v4.0.0 can
  build. Its emitter preserves folded line breaks directly. Do not apply
  the release candidate's extra newline correction a second time.
  The depth and alias options and the output byte limit still apply.
  The stable parser accepts omitted mapping keys as null. Applications
  that require named keys must validate the decoded mapping.
- Run CI with this repository's own `scripts/check.sh` and standard tools
  pinned in `tools/go.mod`: `go vet`, race-enabled tests, glippy, govulncheck,
  gosec, gitleaks and apidiff, plus the existing conformance and fuzz
  scripts. The repository no longer depends on go-library-tools;
  `.golib.yaml`, `modules.json`, `packages.json`, the cspell setup, the API
  text baselines and the `.verification` evidence are removed.
- List every value explicitly in the BSON type and `reflect.Kind` switches
  for the Golib lint floor. Encoding and decoding results are unchanged.

## [3.2.0] - 2026-11-04

### Added

- Add `jsonwire.DecodeOptions.MaxValues`, `MaxObjectMembers` and
  `MaxNumberBytes`, optional budgets on the total number of JSON values, the
  members of each object and the text of each number. They are checked before
  assignment, refusals match `wire.ErrSizeLimit` and zero keeps the existing
  behavior. WIRE-DEC-003 sha256:e509a6920e3fafa106e91fbd722253a7d3b681c050ea6266e0f2dcbeeac1b010
- Add `jsonwire.DecodeOptions.UseNumber`, which decodes numbers in
  interface-typed destinations as `json.Number` with their exact text instead
  of float64, and `jsonwire.Validate` and `jsonwire.ValidateReader`, which
  check one JSON value under the same byte, UTF-8, duplicate-name and budget
  policy without a target. WIRE-DEC-005 sha256:b9ba2d6bf779734bbe87731cb34cccbc88bc29c460bf1c532e3086509a7c379e
- Add `xmlwire.EncodeOptions.Charset`, which writes US-ASCII, ISO-8859-1 or
  Windows-1252 (with a matching declaration when `IncludeHeader` is set) and
  fails without output on a character the encoding cannot represent;
  `MaxBytes` caps the converted bytes. Add `xmlwire.Nillable`, which keeps
  absent, `xsi:nil` and value states of an optional element distinct and
  rejects empty content for numeric and boolean values that have no XML or
  text unmarshaler of their own; encoding refuses a present value whose
  `Value` is a nil pointer, at any depth, instead of writing it as absent.
  WIRE-DEC-006 sha256:6995db76cb90264e72c962e1e6710bda1a42f837f940976daa7d4a45d7221b62

### Compatibility

- `jsonwire.DecodeOptions` and `xmlwire.EncodeOptions` gain fields, so unkeyed
  literals of them must become keyed literals.

## [3.1.0] - 2026-10-30

### Added

- Add `jsonwire.DecodeOptions.ReplaceInvalidUTF8`, an opt-in mode for
  third-party payloads that replaces each invalid UTF-8 byte inside a string
  with U+FFFD exactly as encoding/json does, instead of rejecting the payload.
  Invalid bytes outside strings remain parse failures and the default still
  rejects invalid UTF-8. `json.RawMessage` and `json.Unmarshaler` targets
  receive the original invalid bytes.
- Add `jsonwire.DecodeOptions.MaxNestedLevels`, an optional cap on nested
  arrays and objects checked before assignment, with refusals matching
  `wire.ErrSizeLimit`. Zero keeps the existing behavior; values above
  encoding/json's 10,000-level cap are rejected as invalid options.
  WIRE-DEC-003 sha256:89f4f008959bc22e7b879a456d4630b2ad93a7351f5667fffa57381247f75452

### Fixed

- The duplicate-name preflight no longer refuses numbers outside the float64
  range, such as `1e400`, that a `json.Number` target accepts.

### Documentation

- Duplicate-name rejection compares names exactly, while struct decoding
  matches names case-insensitively; the security decision now says it stops
  exact-name smuggling only.
  WIRE-DEC-005 sha256:72871b50221bd3fd1940373c302ac59b0375046a25a860f1d8125853f8e3392b

### Compatibility

- `DecodeOptions` gains fields, so unkeyed `DecodeOptions{...}` literals must
  become keyed literals.

## [3.0.3] - 2026-10-22

### Changed

- Publish the current source and documentation with a fresh immutable tag.
- Build with Go 1.27.3 to address GO-2026-6809 in `crypto/x509`.
  Consumers should use Go 1.27.3 or newer.

## [3.0.2] - 2026-10-13

This entry records a prepared patch; adopt it only after the public v3.0.2 tag
and module artifacts are available.

### Fixed

- Preserve SOAP Header, Body and Fault lexical XML through length-changing
  charset conversion without source-coordinate corruption or exact-capacity
  panics. Captured sections are UTF-8 after conversion; `RawXML` remains the
  exact original envelope. UTF-8 inputs and public signatures are unchanged.
  [fcb3439362](https://github.com/faustbrian/go-wire/commit/fcb3439362e44e01b0f8d4cf5742dcdfcfd84939)

### Changed

- Declare the nine native format and round-trip fuzz targets and use bounded
  published verification while retaining full release qualification. Align
  authenticated shared tooling and enforce source-documentation checks.
  [acbcbc154a](https://github.com/faustbrian/go-wire/commit/acbcbc154a6f3f221b17ca1b455f7e09582889fa),
  [a27b06cf5e](https://github.com/faustbrian/go-wire/commit/a27b06cf5ef3b1fed4bccf767ad5f8d5206da209),
  [1ee9b83aed](https://github.com/faustbrian/go-wire/commit/1ee9b83aedc4d2e224e071b73311108aa9436489),
  [b8c41894d0](https://github.com/faustbrian/go-wire/commit/b8c41894d0659f67df8c1391df7135a456de0165)
- Add monthly main-only selected assurance for one declared native fuzz target,
  without making mutation or full campaigns ordinary pull-request gates.
  [df0b01f785](https://github.com/faustbrian/go-wire/commit/df0b01f7859b0f6518e59fd3222b568e0f0cc100)
- Pin development and CI to Go 1.27.2 while preserving the public Go 1.27.0
  minimum and unchanged Go runtime dependency locks.
  [da3c782122](https://github.com/faustbrian/go-wire/commit/da3c7821229f513626b9e2a09a36745f6bd97a7a)
- Include npm documentation-tool dependencies in repository update monitoring.
  [f3b6c8d513](https://github.com/faustbrian/go-wire/commit/f3b6c8d5135fefcf1d5357e4b51bafec666f0b6b)

### Documentation

- Clarify the published v3 security boundary, separate earlier major-version
  contracts, and distinguish current adoption limits from historical audits.
  [693b66be7f](https://github.com/faustbrian/go-wire/commit/693b66be7f305df5d0e8bbdeec10db548f0ff51c)
- Clarify codec ownership, partial target/write failures, callback and reader
  lifecycle, phase-specific limits and deterministic-versus-canonical output.
  Document JSON normalization's default output quota and XML root inspection
  scope while preserving executable behavior and pinned protocol inputs.
  [e8d4c0c85e](https://github.com/faustbrian/go-wire/commit/e8d4c0c85e024766ee9901083d26a649f57addb2)
- Standardize the repository's risk-based development and release policy.
  [57d269be30](https://github.com/faustbrian/go-wire/commit/57d269be30ace3978e39c3a5d428377e67272e65)
- Connect adoption navigation and source-package maps without treating frozen
  ecosystem cohorts as current package-release qualification.
  [5d750e39b4](https://github.com/faustbrian/go-wire/commit/5d750e39b44c439796004f402292255a06ad15d2)

### Maintenance

- Prepare the patch metadata without changing codec APIs or dependency locks.
  [98b3ad686e](https://github.com/faustbrian/go-wire/commit/98b3ad686e40cd2186a031085aae19b94ede0abd)
- Add regression coverage for live charset handoff and readers returned with
  conversion errors, preserving partial-reader ownership and error causes.
  [74e5359fd6](https://github.com/faustbrian/go-wire/commit/74e5359fd6a036d0c6a751cf4d230d0f105c83c4),
  [ce691b1e75](https://github.com/faustbrian/go-wire/commit/ce691b1e7522a9a95e5a894a6823c5cb07639690)
- Reconcile reviewed specification discovery feeds and narrow source-bound
  mutation dispositions without treating historical failures as passing runs.
  [b6d7d14cd6](https://github.com/faustbrian/go-wire/commit/b6d7d14cd69771d7188d1723b27e7272857e9d73),
  [e16e4f032a](https://github.com/faustbrian/go-wire/commit/e16e4f032ab08a6797dfbc6a9d1b46afaa324b3f)

Prepared source accountability covers the 17 non-merge commits from public
`v3.0.1` (`060791370b0035fcdfd61b3883e13b7d1b2bc1e6`) through
`ce691b1e7522a9a95e5a894a6823c5cb07639690`, each linked once above. This
prose-only release alignment is outside that frozen history range.

## [3.0.1] - 2026-10-08

### Changed

- Align the reusable CI workflow and bootstrap verifier sources so
  metadata-only verification uses the supported history scanner.
  Codec implementations and runtime dependency locks remain unchanged.

## [3.0.0] - 2026-10-06

### Changed

- Update the documentation TOML parser dependency to 1.9.0 to fix its
  reported resource-exhaustion issue without changing Go runtime dependencies.

- Use the root module `github.com/faustbrian/go-wire/v3` for the
  incompatible MessagePack option and accepted-input changes below. Migrate
  all Wire imports together and use keyed decode options; cross-major errors
  and sentinels have distinct identities. Version 2 remains available for
  consumers not migrating to the new major.

- Determine recursive MessagePack key projection support before preparing
  reflected values or tuples. Unsupported components retain driver-owned
  decoding instead of uncharged projection preparation.

- Admit aggregate MessagePack values and conservative raw/projected key work
  before generic materialization, with finite inclusive decode defaults and
  expanded built-in array-key preparation accounting. Limit refusal preserves
  the destination and does not invoke destination codecs. New option fields
  require keyed-literal migration and tighten acceptance in this major;
  final driver allocations and cancellation remain separate work.

- Reject built-in MessagePack destination map-key collisions before decoding
  into the target, including numeric-width and string/binary projections in
  known map and unambiguous field shapes. Explicit duplicate-key opt-in remains
  last-key-wins. This major tightens acceptance;
  opaque codecs and ambiguous struct projections remain separate boundaries.

- Adopt the `go-library-tools` v1.3.0 schema-v2 cohesion contract and local
  `make cohesion` gate without changing wire APIs or runtime behavior.
- Pin reusable CI to the immutable v1.3.0 workflow and enforce cohesion
  metadata in the repository's required CI contract.

- Adopt checksum-pinned `go-library-tools` v1.2.0 and its immutable workflow
  so CI executes specification governance while keeping format-specific
  conformance, interoperability, mutation, and benchmark evidence in this
  repository.

### Documentation

- Record reported RFC 9110 Errata ID 9164 as behavior-neutral because HTTP
  grammar remains caller-owned policy, while retaining the prior Errata ID
  9162 review and the immutable RFC 9110 source binding.

- Link the support policy from the root documentation entry points.

- Record the reviewed Go releases-feed representation change as
  behavior-neutral for the unchanged immutable Go 1.26.6 source contracts.

- Replace commit-pinned installation and pre-v1 guidance with the published
  v1.0.0 release, exact Go 1.26.6 minimum, stable compatibility contract, and
  a package-level compiler-checked example.

- Record the reviewed Go release-feed change through Go 1.27.1 as
  behavior-neutral for the pinned Go 1.26.6 JSON, XML, errors, and language
  contracts; Go 1.27 adoption remains a separate decision review.

- Record the reviewed FIDO Alliance feed change as behavior-neutral for the
  pinned CTAP 2.2 deterministic-CBOR profile; replacing the general-news feed
  with a specification-specific release authority remains future maintenance.

- Record reported RFC 9110 Errata ID 9162 as behavior-neutral because HTTP
  field combination remains caller-owned transport policy; re-review it if the
  erratum becomes verified or the package ownership boundary changes.

- Publish the module's family, capabilities, ownership, lifecycle, supported
  environments, package selection, and delivery status, and link the README to
  the immutable v1.3.0 ecosystem index and family guidance.

- Make the [specification decision register](docs/specification-decisions.md)
  machine-auditable with exact source and change-authority monitoring,
  attributable conformance evidence, classified maintained-peer results, and
  durable decision history.

  - WIRE-DEC-001 sha256:f1fc52ef8464874e7b8cebcae98161f7c9296128e9a8913fcf918b97fe2f0728
  - WIRE-DEC-002 sha256:f4dee326c94a5de595cbd5e0aea03414fd8ec444be92fd1ca25adcaef4a46f6d
  - WIRE-DEC-003 sha256:1dd67beed03dbeb91bdef10c77f6f8c21cd0c8326720861437f9ce1ae179ee98
  - WIRE-DEC-004 sha256:162b1cb67101d82b7732701b50193d49f2702908450227ecae9068777b5c91f5
  - WIRE-DEC-005 sha256:74528fbf1f9dae53b31e20152c679fe0614de1d4a3f45c1fa19179b6a99cb620
  - WIRE-DEC-006 sha256:a283308985c948563734b7f69e182e97ca844068e43e1cc9f5b09fcceb419e98
  - WIRE-DEC-007 sha256:c781bb6f45e052079ba1b1dbdb37b3184606c72abae012848ab23a1d7cc2d73c
  - WIRE-DEC-008 sha256:c5ce0457d9c8f828dfebef5c5d4467760836fcd58bb2b4b6291fe4bc76df4953
  - WIRE-DEC-009 sha256:3739785c9c34062134e2cbe7d38b974da151e1711ced5e16119184b7c0060e91
  - WIRE-DEC-010 sha256:57459c19b8ef283a3891ef4bc4d44efa1f1f4d211af4a9e74a533721c08f03f9
  - WIRE-DEC-011 sha256:78340a1b77fad0a94fdd12875dd851446ff46fea84d92f4eb1766f9fb6637909
  - WIRE-DEC-012 sha256:bbf48898109b852fe1b5784511c0bb5aa308162ceacd10b8777023fa391f9491
  - WIRE-DEC-013 sha256:4a7375048cd8a95c1b37ecaae2e5d21c7dbb97b5e95c544d12fd2db1ccb29b7b
  - WIRE-DEC-014 sha256:26d5aafc3d7e2bbf9304d04d9c0e1bf435968260b18dd05043fef4d1666596bd
  - WIRE-DEC-015 sha256:a78c203aaf7314a61baa093d7e80e87171e8695c570f7e0b443b4ddda227be66
  - WIRE-DEC-016 sha256:977cc72dfe7abd290dff31fa27f8150c26c0c27b4704e31427aabca3e7dffd52

- Remove the archived monorepo documentation link; package guidance remains in
  the repository-owned documentation.

## [2.0.0] - 2026-10-03

### Fixed

- Preserve YAML scalar values and mapping keys, including marker-like text
  inside block contents or multiline quoted strings. Explicit indentation
  follows the emitted mapping or sequence layout, including root and nested
  tab-leading block scalars.

- Preserve blocks nested inside explicit collection keys and values. Keep
  plain scalar content unchanged at large configured byte limits rather
  than wrapping it into marker-like continuation lines.

- Preserve marker-like scalar text inside inline flow collections and
  trailing comments while repairing real blocks after empty collection keys.

- Preserve emitted carriage returns and Unicode line breaks in comments and
  scalar bodies while repairing subsequent tab-leading block values.

- Preserve authored folded YAML values across ordinary and more-indented
  line transitions and trailing breaks. Admit the inclusive final byte quota
  after bounded provider-output normalization without repeating callbacks.

- Upgrade CBOR decoding to reject dynamically non-comparable typed map keys
  as parse errors instead of panicking. Comparable keys and the default
  prohibition on tags remain unchanged.

### Changed

- Publish the major module as `github.com/faustbrian/go-wire/v2`. Update all
  Wire imports together; v1 and v2 error types and sentinels are distinct.

- Harden XML and SOAP built-in charset conversion with bounded raw input and
  labels, pre-read allowlist rejection, and private categorical diagnostics.
  Add `xmlwire.CharsetReaderWithLimit` for explicit quotas. Custom charset callbacks remain caller-owned.

- Make shared wire errors and SOAP fault errors render categorical text only,
  retaining original diagnostic fields, causes, and error classification.
  Use typed causes and fault fields instead of previous diagnostic text.
  WIRE-DEC-014 sha256:1238f483bf726688031a864be2082b503cdc4566830dc16ecbaf25f58d12bac9

- Validate nested BSON structure and CodeWithScope scopes before decoding,
  retain structural checks with duplicate-key opt-in, and require consecutive
  array indices. Iterative raw validation permits 100 nested containers below
  the root; encoding checks output after codec work. These acceptance changes
  do not provide pre-encoding allocation protection.
  WIRE-DEC-012 sha256:bcc48febdf249b122ae7bbed2aff0ef5ba84ceeda0a501589276d6d673fec20c

- Adopt MongoDB driver v2.9.1 while retaining external BSON driver aliases;
  driver network and GridFS operations remain outside the module's imported
  package boundary.

### Documentation

- Record the 2026-10-02 FIDO Alliance feed review while retaining the exact
  CTAP 2.2 normative PDF and deterministic-CBOR profile.

- Align the codec dependency table with the CBOR v2.9.4 and BSON v2.9.1
  module pins.

## [1.0.0] - 2026-08-25

### Changed

- Validate action pinning from the standalone repository root and leave
  repository-foundation policy to the authoritative repository contract.

- Exclude intentional nested modules from root local-proxy archives so local,
  bootstrap, CI, and public module checksums describe the same source
  boundary.

- Track the pinned documentation-tool lockfile so clean CI checkouts install
  the exact validated cspell dependency.

- Reconcile standalone dependency checksums against deterministic current
  module archives so CI, local verification, and release consumers resolve
  identical content.

- Harden standalone documentation validation with deterministic spelling and
  link checks, package-specific documentation gates, and repository-local
  contributor guidance.

### Documentation

- Replace obsolete standalone-repository links and workflow claims with
  monorepo-canonical targets and current release guidance.

- Link the package README to the repository-wide Golib documentation portal.

### Compatibility

- Added a pinned module export baseline so incompatible public API changes
  fail the canonical repository gate.

### Changed

- Publish the module from its standalone `github.com/faustbrian/go-wire` identity while preserving its documented API and behavior.
- Hardened codec boundary coverage with exact byte, depth, numeric, charset,
  alias, fragment, and SOAP fault assertions, and bounded mutation execution
  for malformed XML and SOAP parser mutants.
- Link the conformance source matrix directly to the canonical specification
  decision register.
- Added the `GO-SAFETY-1` ownership, concurrency, race, fuzz, resource, and
  benchmark standard with an executable `make safety` gate.
- Moved AI planning and hardening briefs into `.ai/` and clarified the
  separate purposes of project and third-party notice files.

### Added

- A specification decision register, pinned normative-source manifest, and
  executable conformance gate covering the observable JSON, XML, SOAP, YAML,
  TOML, MessagePack, CBOR, and BSON policy choices.
- Opt-in recursive duplicate-name rejection for bounded JSON decoding before
  the destination value can be mutated.
- A standardized OSS repository skeleton covering policy, documentation,
  legal notices, Go tooling, pinned CI, security, and release automation.
- CI resolves the latest supported Go 1.25 patch while `go.mod` declares the
  portable Go 1.25 minimum.
- Evidence-driven audit and hardening goal covering every supported format,
  parser resource safety, codec dependencies, and read/write boundaries.
- A shared `wire.Error` model with parse, validation, unsupported-format,
  envelope, and SOAP-fault classifications.
- Size-limit, invalid-target, and encoding classifications shared by every
  format package.
- Explicit JSON, XML, SOAP, YAML, TOML, MessagePack, CBOR, and BSON format
  identifiers.
- Opt-in JSON/XML format detection based on the first significant byte.
- Bounded JSON byte-slice and reader decoding with optional unknown-field
  rejection and single-value enforcement.
- Deterministic JSON encoding with configurable indentation and HTML escaping.
- Explicit JSON normalization that strips a UTF-8 BOM, compacts whitespace,
  orders object keys, and preserves number lexemes.
- JSON fixtures, malformed-input regression tests, fuzz seeds, and parse and
  encode benchmarks.
- Bounded strict XML decoding, opt-in non-strict recovery, exact
  namespace-aware root validation, and resolved-root inspection.
- Deterministic XML encoding with optional declaration and indentation.
- Built-in, explicit charset conversion for UTF-8, US-ASCII, ISO-8859-1, and
  Windows-1252, including rejection of invalid or undefined bytes.
- Namespace, malformed-document, charset, and trailing-root XML fixtures and
  regressions, plus fuzz seeds and parse and encode benchmarks.
- Bounded SOAP 1.1 and 1.2 envelope parsing with exact raw envelope, header,
  and body access and namespace-preserving body decoding.
- Typed SOAP 1.1 and 1.2 fault extraction, localized SOAP 1.2 reasons,
  subcodes, details, and `errors.Is` classification.
- Deterministic envelope and fault serialization from validated raw fragments.
- SOAP envelope, fault, malformed-input, structural-regression, fuzz, and
  benchmark coverage.
- Compile-checked examples and adoption documentation covering quickstart,
  architecture, the complete public API, supported formats, behavioral
  guarantees, limitations, and rollout guidance.
- End-to-end JSON, XML, and SOAP examples, a scenario cookbook, FAQ, and
  error-focused troubleshooting guide.
- Migration, versioning, release, contribution, security, conduct, and roadmap
  documentation for open-source operation.
- Reproducible local formatting, vet, lint, race-test, 100% coverage, fuzz,
  benchmark, documentation-link, and vulnerability quality gates.
- GitHub Actions for the Go 1.25 and 1.26 build/race-test matrix,
  formatting, static analysis, lint, exact coverage, documentation, fuzz smoke,
  benchmark smoke, and vulnerability scanning.
- Scheduled extended fuzzing and benchmark baselines, Dependabot configuration,
  and an interoperability-focused pull request template.
- Tagged release automation that validates SemVer tags and changelog entries,
  reruns quality and security gates, creates a deterministic source archive and
  checksum, and publishes a GitHub Release with extracted notes.
- Explicit method-level documentation for every exported error API.
- JSON and XML writer APIs, typed SOAP header/body encoding, and SOAP envelope
  and fault writer APIs for symmetric input and output handling.
- Bounded YAML read/write APIs with duplicate-key and multi-document policy,
  alias and merge controls, expansion limits, deterministic output, fixtures,
  fuzzing, and benchmarks.
- Complete TOML document read/write APIs with strict-field metadata, native
  datetime handling, checked numeric conversion, deterministic output,
  fixtures, fuzzing, and benchmarks.
- MessagePack read/write APIs with exact one-object enforcement, map-key and
  extension policy, checked numeric widths, timestamp support, deterministic
  map encoding, fixtures, fuzzing, and benchmarks.
- Canonical, Core Deterministic, and CTAP2 CBOR read/write profiles with tag,
  indefinite-length, duplicate-key, and resource-limit policy, plus fixtures,
  fuzzing, and benchmarks.
- BSON document read/write APIs with recursive duplicate-key rejection, exact
  length validation, ordered and raw document support, ObjectID and datetime
  aliases, checked numeric conversion, fixtures, fuzzing, and benchmarks.
- Pinned, reviewed YAML, TOML, MessagePack, CBOR, and BSON codec dependencies
  with documented maintenance, security, and residual-risk rationale.
- Compile-checked round-trip examples and full API, format, migration,
  adoption, security, troubleshooting, and dependency documentation for all
  eight supported formats.
- A distinct `wire.ErrWrite` classification for destination failures.
- Consistent repository automation for generated portable AI documentation,
  dependency review, and guarded semantic release commands.
- Configurable output byte limits for every JSON, XML, SOAP, YAML, TOML,
  MessagePack, CBOR, and BSON byte and writer encoding path. Zero selects the
  safe 1 MiB default.
- Size-bounded SOAP raw-envelope and fault APIs through `MarshalOptions`,
  `MarshalWithOptions`, `MarshalWriterWithOptions`,
  `MarshalFaultWithOptions`, and `MarshalFaultWriterWithOptions`.

### Changed

- The minimum supported Go version is Go 1.25.0; later Go 1.25 patch
  releases and newer language versions are supported.
- Fuzz, benchmark, release, and documentation automation now covers YAML,
  TOML, MessagePack, CBOR, and BSON alongside JSON, XML, and SOAP.
- Corrected codec troubleshooting and migration guidance to use the exported
  option and profile names, describe YAML's actual safe defaults, distinguish
  legacy size classifications, and document BSON double truncation as
  explicitly lossy.
- MessagePack decoding now enforces configurable safe defaults of 32 nesting
  levels, 131,072 array elements, and 65,536 map pairs. Structural limit
  failures are classified as `wire.ErrSizeLimit`.
- MessagePack decoding now rejects duplicate map keys recursively by default,
  with explicit last-key-wins compatibility through `AllowDuplicateKeys`.
- BSON now re-exports the official array, raw value, Decimal128, binary, regex,
  timestamp, JavaScript, scoped code, sentinel, pointer, and symbol types.
- Published the evidence-driven hardening report, threat model, per-format
  conformance matrix, allocation policy, dependency residual risks, and
  pre-v1 semantic-version recommendation.
- Writer APIs now complete encoding within the configured output quota before
  writing, so an encode limit failure cannot emit a partial destination
  payload.

### Fixed

- Keep module-archive tests scoped to files shipped with the wire module;
  repository-root workflow policy remains owned by the root verification gate.
- Bound fuzz-smoke concurrency to avoid deadline flakes on high-core hosts.
- MessagePack now performs allocation-safe structural preflight for impossible
  collection lengths and composite map keys. Numeric preflight rejects
  narrowing overflow in typed maps, array-encoded structs, and automatically
  inlined embedded fields before the decoder can apply a lossy Go conversion.
- MessagePack structural validation now stops recursive traversal and compact
  collection allocation amplification at explicit caller-configurable limits.
- All typed encoders now reject cyclic values and nesting beyond 1,000
  traversed levels before recursive codecs can exhaust the process stack.
- MessagePack numeric preflight now also prevents duplicate keys from being
  silently overwritten before assignment.
- BSON documentation and tests now prove Decimal128, binary subtype, and regex
  interoperability instead of claiming it from an incomplete alias set.
- JSON decoding and normalization now reject invalid UTF-8 as a parse failure
  instead of silently accepting replacement characters.
- XML tests now prove directive handling, non-expansion of declared entities,
  and embedded-NUL rejection.
- SOAP tests now prove fault text and language attributes cannot inject XML
  while validated raw Detail fragments remain explicit.
- Cross-format writer regressions now prove zero-progress destinations are
  rejected as `wire.ErrWrite`, including all three SOAP writer families.
- CBOR tests now lock simple-value, tagged-bignum, and preferred integer and
  shortest-float behavior to the selected deterministic profile.
- TOML tests now lock dotted-key conflicts, special floats, and arrays of
  tables to the documented dependency behavior.
- YAML tests now lock custom tags, core-schema implicit values, and typed
  non-JSON map keys to the documented compatibility boundary.
- YAML now classifies the dependency's built-in excessive-alias and maximum
  nesting protections as `wire.ErrSizeLimit`, matching caller-configured
  resource limits.
- YAML merge-key rejection now follows the parsed merge tag without rejecting
  an ordinary quoted `<<` scalar value.
- Every encoder now rejects output beyond its configured byte limit as
  `wire.ErrSizeLimit` instead of allowing unbounded output buffering.
- SOAP raw header, body, and fault Detail fragments that cannot fit the output
  quota are rejected before XML validation allocates a wrapper copy.
- Package-local boundary regressions now prove exact, undersized, negative,
  and dependency-construction behavior while retaining 100% production
  statement coverage.
- XML and SOAP parsing now enforce a configurable 1,000-element default token
  depth and classify excess nesting as `wire.ErrSizeLimit`.
- A cross-format round-trip fuzzer now proves writer/reader semantic parity for
  bounded strings, signed integers, and booleans across all eight formats.
- YAML block scalars now use an explicit indentation indicator, preventing the
  YAML v4 emitter from producing tab-leading multiline output that its own
  parser rejects.
- JSON, XML, and SOAP input byte limits now use `wire.ErrSizeLimit`, and their
  invalid decode targets now use `wire.ErrTarget`, matching every other format.
- Hostile-reader regressions prove every streaming decoder reads no more than
  `MaxBytes + 1` bytes before rejecting an oversized source.
- Cross-format target tests prove successful reuse and record partial mutation
  on conversion failure; adversarial benchmarks cover hostile decode shapes
  and cyclic encodes with allocation counts.
- Decoder fuzz corpora now seed empty/whitespace input, deep nesting,
  duplicates, invalid encodings and numbers, multiple documents, aliases,
  tags/extensions, and malformed binary length fields as applicable.
- Dependency-differential tests lock the wrapper's stricter invalid-UTF-8 and
  duplicate-key policies and the YAML block-indentation repair against pinned
  codec behavior.
- A compiler-derived public API inventory test and audit evidence ledger map
  every exported option, boundary requirement, format hazard, fuzzer, and
  benchmark to traceable tests.
- An all-format input-shape matrix locks empty, whitespace-only, truncated, and
  concatenated behavior, including binary whitespace-as-data semantics.
- The public API inventory parses production files explicitly without the
  deprecated Go 1.25 `parser.ParseDir` helper.
- Cross-format malformed-input regressions ensure classified decoder errors do
  not echo sensitive values from the payload, and failed-target coverage avoids
  promising a dependency-specific partial-assignment order.
- The final hardening verdict records Go 1.25 compatibility, symmetric bounded
  APIs, current direct codec dependencies, and the remaining upstream risks.

[Unreleased]: https://github.com/faustbrian/go-wire/compare/v3.8.0...HEAD
[3.8.0]: https://github.com/faustbrian/go-wire/compare/v3.7.1...v3.8.0
[3.7.1]: https://github.com/faustbrian/go-wire/compare/v3.7.0...v3.7.1
[3.7.0]: https://github.com/faustbrian/go-wire/compare/v3.6.0...v3.7.0
[3.6.0]: https://github.com/faustbrian/go-wire/compare/v3.5.0...v3.6.0
[3.5.0]: https://github.com/faustbrian/go-wire/compare/v3.4.0...v3.5.0
[3.4.0]: https://github.com/faustbrian/go-wire/compare/v3.3.0...v3.4.0
[3.3.0]: https://github.com/faustbrian/go-wire/compare/v3.2.1...v3.3.0
[3.2.1]: https://github.com/faustbrian/go-wire/compare/v3.2.0...v3.2.1
[3.2.0]: https://github.com/faustbrian/go-wire/compare/v3.1.0...v3.2.0
[3.1.0]: https://github.com/faustbrian/go-wire/compare/v3.0.3...v3.1.0
[3.0.3]: https://github.com/faustbrian/go-wire/compare/v3.0.2...v3.0.3
[3.0.2]: https://github.com/faustbrian/go-wire/compare/v3.0.1...v3.0.2
[3.0.1]: https://github.com/faustbrian/go-wire/compare/v3.0.0...v3.0.1
[3.0.0]: https://github.com/faustbrian/go-wire/releases/tag/v3.0.0
[1.0.0]: https://github.com/faustbrian/go-wire/releases/tag/v1.0.0
[2.0.0]: https://github.com/faustbrian/go-wire/compare/v1.0.1...v2.0.0
