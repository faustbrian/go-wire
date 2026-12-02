package msgpackwire

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"math"
	"reflect"
	"strings"
	"time"

	"github.com/faustbrian/go-wire/v3"
	"github.com/faustbrian/go-wire/v3/internal/outputlimit"
	"github.com/faustbrian/go-wire/v3/internal/valuecheck"
	"github.com/vmihailenco/msgpack/v5"
	"github.com/vmihailenco/msgpack/v5/msgpcode"
)

// DefaultMaxBytes is the default maximum MessagePack object size.
const DefaultMaxBytes int64 = 1 << 20

const (
	// DefaultMaxNestedLevels bounds recursive arrays and maps.
	DefaultMaxNestedLevels = 32
	// DefaultMaxArrayElements bounds allocation amplification from arrays.
	DefaultMaxArrayElements = 128 << 10
	// DefaultMaxMapPairs bounds allocation amplification from maps.
	DefaultMaxMapPairs = 64 << 10
	// DefaultMaxTotalValues bounds aggregate containers, keys and values.
	DefaultMaxTotalValues = 256 << 10
	// DefaultMaxKeyComparisonWork bounds conservative key-comparison units.
	DefaultMaxKeyComparisonWork = 8 << 20
)

// ErrPayloadTooLarge identifies MessagePack objects over the byte limit.
var ErrPayloadTooLarge = errors.New("payload exceeds size limit")

// DecodeOptions controls MessagePack decoding and integer interoperability.
type DecodeOptions struct {
	// MaxBytes caps supplied input bytes; zero selects DefaultMaxBytes; negative values fail.
	MaxBytes int64
	// MaxNestedLevels caps recursive array/map levels; zero selects DefaultMaxNestedLevels.
	MaxNestedLevels int
	// MaxArrayElements caps each declared array length before generic materialization; zero
	// selects its finite default.
	MaxArrayElements int
	// MaxMapPairs caps each declared map length before generic materialization; zero selects
	// its finite default.
	MaxMapPairs int
	// MaxTotalValues counts every container, scalar, key and value once.
	// Zero selects DefaultMaxTotalValues; negative values are invalid.
	MaxTotalValues int
	// MaxKeyComparisonWork bounds conservative examined-byte/value units,
	// including supported expanded array-key preparation. Zero selects the
	// default; negative values are invalid. This is not a CPU or heap quota.
	MaxKeyComparisonWork int64
	// AllowDuplicateKeys skips raw/projected duplicate checks and comparison reservations, but
	// retains structural and numeric-fit admission.
	AllowDuplicateKeys bool
	// DisallowUnknownFields requests driver rejection of unknown struct fields.
	DisallowUnknownFields bool
	// NormalizeNumericWidths selects loose interface decoding, including numeric widening and
	// binary-to-string conversion; typed destination policy remains separate.
	NormalizeNumericWidths bool
}

// EncodeOptions controls deterministic MessagePack serialization.
type EncodeOptions struct {
	// MaxBytes caps returned encoded bytes; zero selects DefaultMaxBytes; negative values fail.
	MaxBytes int64
	// CompactIntegers selects compact driver integer representation instead of retaining
	// encoded widths.
	CompactIntegers bool
	// CompactFloats selects compact driver float representation where supported.
	CompactFloats bool
	// StructAsArray encodes structs positionally; peers must share the same field order.
	StructAsArray bool
}

// Decode borrows payload and parses exactly one object into a non-nil pointer.
// Raw and supported projected-key refusal precede destination assignment, but
// failed driver decoding is not transactional. Numeric preflight rejects integer
// narrowing and floating-point narrowing loss, not all integer-to-float changes;
// the pinned driver can convert uint64 through int64 for floating destinations.
// Use explicit integer targets when exact integer representation is required.
func Decode(payload []byte, target any, options DecodeOptions) error {
	return DecodeReader(bytes.NewReader(payload), target, options)
}

// DecodeReader buffers a borrowed reader through EOF or size refusal before target
// decoding. Reader is never closed and there is no context API. Target must be a
// non-nil pointer; codec/strictness failures can leave it mutated. Keep custom
// codecs bounded and do not reuse a failed target without resetting it.
func DecodeReader(reader io.Reader, target any, options DecodeOptions) error {
	if err := validateTarget(target); err != nil {
		return wrap(wire.ErrorKindTarget, "decode", err)
	}
	if err := validateOptions(options); err != nil {
		return wrap(wire.ErrorKindValidation, "decode options", err)
	}
	payload, err := readBounded(reader, options.MaxBytes)
	if err != nil {
		return err
	}
	budget := newAdmissionBudget(options)
	if err := validateMessagePackStructure(payload, options, budget); err != nil {
		kind := wire.ErrorKindParse
		if errors.Is(err, errStructuralLimit) {
			kind = wire.ErrorKindSizeLimit
		}
		return wrap(kind, "decode", err)
	}
	decoder := msgpack.NewDecoder(bytes.NewReader(payload))
	decoder.DisallowUnknownFields(options.DisallowUnknownFields)
	decoder.UseLooseInterfaceDecoding(options.NormalizeNumericWidths)
	if err := validateNumericPayload(payload, target, options, budget); err != nil {
		kind := wire.ErrorKindValidation
		if errors.Is(err, errDuplicateKey) {
			kind = wire.ErrorKindParse
		}
		if errors.Is(err, errStructuralLimit) {
			kind = wire.ErrorKindSizeLimit
		}
		return wrap(kind, "decode", err)
	}
	if err := decoder.Decode(target); err != nil {
		return classifyDecodeError(err, target)
	}
	return nil
}

var errStructuralLimit = errors.New("MessagePack structural limit exceeded")

var errDuplicateKey = errors.New("duplicate MessagePack map key")

func validateOptions(options DecodeOptions) error {
	switch {
	case options.MaxBytes < 0:
		return errors.New("max bytes must not be negative")
	case options.MaxNestedLevels < 0:
		return errors.New("max nested levels must not be negative")
	case options.MaxArrayElements < 0:
		return errors.New("max array elements must not be negative")
	case options.MaxMapPairs < 0:
		return errors.New("max map pairs must not be negative")
	case options.MaxTotalValues < 0:
		return errors.New("max total values must not be negative")
	case options.MaxKeyComparisonWork < 0:
		return errors.New("max key comparison work must not be negative")
	default:
		return nil
	}
}

// Encode borrows a stable acyclic graph and requests the driver's sorted-map
// encoding. Sorting is shape-dependent, not a universal canonical MessagePack
// profile. MaxBytes caps retained output, not custom codec work or preflight heap.
// Errors return no payload; compact/array options change peer representation.
func Encode(value any, options EncodeOptions) ([]byte, error) {
	if err := valuecheck.Validate(value); err != nil {
		return nil, wrap(wire.ErrorKindEncode, "encode", err)
	}
	output, err := outputlimit.New(options.MaxBytes, DefaultMaxBytes)
	if err != nil {
		return nil, wrap(wire.ErrorKindValidation, "encode options", err)
	}
	encoder := msgpack.NewEncoder(output)
	encoder.SetSortMapKeys(true)
	encoder.UseCompactInts(options.CompactIntegers)
	encoder.UseCompactFloats(options.CompactFloats)
	encoder.UseArrayEncodedStructs(options.StructAsArray)
	if err := encoder.Encode(value); err != nil {
		if errors.Is(err, outputlimit.ErrLimit) {
			return nil, wrap(wire.ErrorKindSizeLimit, "encode", errors.Join(ErrPayloadTooLarge, err))
		}
		kind := wire.ErrorKindEncode
		if strings.Contains(err.Error(), "unsupported") {
			kind = wire.ErrorKindUnsupported
		}
		return nil, wrap(kind, "encode", err)
	}
	return output.Bytes(), nil
}

// EncodeWriter completes serialization before touching a borrowed writer, which
// it never closes. Encoding failure writes nothing; a later write error can leave
// a prefix visible and matches wire.ErrWrite. It is not an atomic publication API.
func EncodeWriter(writer io.Writer, value any, options EncodeOptions) error {
	payload, err := Encode(value, options)
	if err != nil {
		return err
	}
	if writer == nil {
		return wrap(wire.ErrorKindValidation, "write", errors.New("writer must not be nil"))
	}
	if _, err := io.Copy(writer, bytes.NewReader(payload)); err != nil {
		return wrap(wire.ErrorKindWrite, "write", err)
	}
	return nil
}

func validateTarget(target any) error {
	if target == nil {
		return errors.New("target must be a non-nil pointer")
	}
	value := reflect.ValueOf(target)
	if value.Kind() != reflect.Pointer || value.IsNil() {
		return errors.New("target must be a non-nil pointer")
	}
	return nil
}

func readBounded(reader io.Reader, configuredMax int64) ([]byte, error) {
	if reader == nil {
		return nil, wrap(wire.ErrorKindValidation, "read", errors.New("reader must not be nil"))
	}
	maxBytes := configuredMax
	if maxBytes == 0 {
		maxBytes = DefaultMaxBytes
	}
	readLimit := maxBytes + 1
	if maxBytes == math.MaxInt64 {
		readLimit = maxBytes
	}
	payload, err := io.ReadAll(io.LimitReader(reader, readLimit))
	if err != nil {
		return nil, wrap(wire.ErrorKindParse, "read", err)
	}
	if int64(len(payload)) > maxBytes {
		return nil, wrap(wire.ErrorKindSizeLimit, "read", ErrPayloadTooLarge)
	}
	return payload, nil
}

func classifyDecodeError(err error, target any) error {
	message := err.Error()
	if strings.Contains(message, "unknown ext id") {
		return wrap(wire.ErrorKindUnsupported, "decode", err)
	}
	if reflect.ValueOf(target).Elem().Kind() == reflect.Interface &&
		strings.Contains(message, "decoding string/bytes length") {
		return wrap(wire.ErrorKindUnsupported, "decode", errors.New("untyped MessagePack maps require string keys"))
	}
	return wrap(wire.ErrorKindValidation, "decode", err)
}

func validateMessagePackStructure(payload []byte, options DecodeOptions, budget *admissionBudget) error {
	reader := bytes.NewReader(payload)
	decoder := msgpack.NewDecoder(reader)
	limits := structuralLimits{
		maxNestedLevels:  defaultLimit(options.MaxNestedLevels, DefaultMaxNestedLevels),
		maxArrayElements: defaultLimit(options.MaxArrayElements, DefaultMaxArrayElements),
		maxMapPairs:      defaultLimit(options.MaxMapPairs, DefaultMaxMapPairs),
		reader:           reader,
		budget:           budget,
		allowDuplicates:  options.AllowDuplicateKeys,
	}
	if err := validateMessagePackValue(decoder, limits, 0); err != nil {
		return err
	}
	if _, err := decoder.PeekCode(); err == nil {
		return errors.New("multiple MessagePack objects")
	}
	return nil
}

type structuralLimits struct {
	maxNestedLevels  int
	maxArrayElements int
	maxMapPairs      int
	reader           *bytes.Reader
	budget           *admissionBudget
	allowDuplicates  bool
}

func defaultLimit(configured, fallback int) int {
	if configured == 0 {
		return fallback
	}
	return configured
}

func validateMessagePackValue(decoder *msgpack.Decoder, limits structuralLimits, depth int) error {
	if limits.budget != nil {
		if err := limits.budget.visit(); err != nil {
			return err
		}
	}
	code, err := decoder.PeekCode()
	if err != nil {
		return err
	}
	if msgpcode.IsFixedArray(code) || code == msgpcode.Array16 || code == msgpcode.Array32 {
		length, err := decoder.DecodeArrayLen()
		if err != nil {
			return err
		}
		if length > limits.maxArrayElements {
			return fmt.Errorf("%w: array has %d elements, maximum is %d", errStructuralLimit, length, limits.maxArrayElements)
		}
		if depth+1 > limits.maxNestedLevels {
			return fmt.Errorf("%w: nesting exceeds %d levels", errStructuralLimit, limits.maxNestedLevels)
		}
		for range length {
			if err := validateMessagePackValue(decoder, limits, depth+1); err != nil {
				return err
			}
		}
		return nil
	}
	if msgpcode.IsFixedMap(code) || code == msgpcode.Map16 || code == msgpcode.Map32 {
		length, err := decoder.DecodeMapLen()
		if err != nil {
			return err
		}
		if length > limits.maxMapPairs {
			return fmt.Errorf("%w: map has %d pairs, maximum is %d", errStructuralLimit, length, limits.maxMapPairs)
		}
		if depth+1 > limits.maxNestedLevels {
			return fmt.Errorf("%w: nesting exceeds %d levels", errStructuralLimit, limits.maxNestedLevels)
		}
		var keyWeight int64
		for range length {
			var beforeBytes, beforeValues int
			if limits.budget != nil && !limits.allowDuplicates && length > 1 {
				beforeBytes, beforeValues = limits.reader.Len(), limits.budget.values
			}
			if err := validateMessagePackValue(decoder, limits, depth+1); err != nil {
				return err
			}
			if limits.budget != nil && !limits.allowDuplicates && length > 1 {
				span := int64(beforeBytes - limits.reader.Len())
				nodes := int64(beforeValues - limits.budget.values)
				weight, err := accumulateKeyWeight(limits.budget.work, keyWeight, span, nodes)
				if err != nil {
					return err
				}
				keyWeight = weight
			}
			if err := validateMessagePackValue(decoder, limits, depth+1); err != nil {
				return err
			}
		}
		if limits.budget != nil && !limits.allowDuplicates && length > 1 {
			if err := limits.budget.reserveMap(length, keyWeight); err != nil {
				return err
			}
		}
		return nil
	}
	return decoder.Skip()
}

func accumulateKeyWeight(work, accumulated, span, nodes int64) (int64, error) {
	remaining := work - accumulated
	if span > remaining || nodes > (remaining-span)/4 {
		return accumulated, errStructuralLimit
	}
	return accumulated + span + 4*nodes, nil
}

func validateNumericPayload(payload []byte, target any, options DecodeOptions, budget *admissionBudget) error {
	decoder := msgpack.NewDecoder(bytes.NewReader(payload))
	decoder.SetMapDecoder(func(decoder *msgpack.Decoder) (any, error) {
		return decodeNumericMap(decoder)
	})
	var source any
	if err := decoder.Decode(&source); err != nil {
		return nil //nolint:nilerr // the main decoder owns syntax errors
	}
	if !options.AllowDuplicateKeys {
		if err := rejectDuplicateKeys(source); err != nil {
			return err
		}
	}
	if err := validateNumericFit(source, reflect.TypeOf(target)); err != nil {
		return err
	}
	if !options.AllowDuplicateKeys {
		return rejectProjectedKeys(source, reflect.TypeOf(target), options.NormalizeNumericWidths, budget)
	}
	return nil
}

func rejectDuplicateKeys(source any) error {
	switch value := source.(type) {
	case numericMap:
		for index, entry := range value {
			for previous := range index {
				if reflect.DeepEqual(value[previous].key, entry.key) {
					return errDuplicateKey
				}
			}
			if err := rejectDuplicateKeys(entry.key); err != nil {
				return err
			}
			if err := rejectDuplicateKeys(entry.value); err != nil {
				return err
			}
		}
	case []any:
		for _, item := range value {
			if err := rejectDuplicateKeys(item); err != nil {
				return err
			}
		}
	}
	return nil
}

func validateNumericFit(source any, target reflect.Type) error {
	for target.Kind() == reflect.Pointer {
		target = target.Elem()
	}
	if target == reflect.TypeFor[time.Time]() || source == nil {
		return nil
	}
	switch target.Kind() {
	case reflect.Interface:
		return nil
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		value, ok := integerValue(source)
		if !ok || reflect.New(target).Elem().OverflowInt(value) {
			return errors.New("MessagePack integer overflows signed target")
		}
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		value, ok := unsignedValue(source)
		if !ok || reflect.New(target).Elem().OverflowUint(value) {
			return errors.New("MessagePack integer overflows unsigned target")
		}
	case reflect.Float32, reflect.Float64:
		if value, ok := floatValue(source); ok {
			if reflect.New(target).Elem().OverflowFloat(value) ||
				target.Kind() == reflect.Float32 && float64(float32(value)) != value {
				return errors.New("MessagePack float overflows or loses precision in target")
			}
		}
	case reflect.Struct:
		if object, ok := source.(numericMap); ok {
			for _, field := range numericStructFields(target) {
				if value, exists := object.valueByStringKey(field.name); exists {
					if err := validateNumericFit(value, field.target); err != nil {
						return err
					}
				}
			}
			return nil
		}
		object := reflect.ValueOf(source)
		if object.Kind() != reflect.Slice && object.Kind() != reflect.Array {
			return nil
		}
		fields := numericStructFields(target)
		for position, field := range fields {
			if position < object.Len() {
				if err := validateNumericFit(object.Index(position).Interface(), field.target); err != nil {
					return err
				}
			}
		}
	case reflect.Map:
		object, ok := source.(numericMap)
		if !ok {
			return nil
		}
		for _, entry := range object {
			if err := validateNumericFit(entry.key, target.Key()); err != nil {
				return err
			}
			if err := validateNumericFit(entry.value, target.Elem()); err != nil {
				return err
			}
		}
	case reflect.Slice, reflect.Array:
		items, ok := source.([]any)
		if !ok {
			return nil
		}
		for _, value := range items {
			if err := validateNumericFit(value, target.Elem()); err != nil {
				return err
			}
		}
	case reflect.Invalid, reflect.Bool, reflect.Uintptr, reflect.Complex64, reflect.Complex128, reflect.Chan,
		reflect.Func, reflect.Pointer, reflect.String, reflect.UnsafePointer:
		// Other values need no handling here.
	}
	return nil
}

type numericStructField struct {
	name   string
	target reflect.Type
}

func numericStructFields(target reflect.Type) []numericStructField {
	fields := make([]numericStructField, 0, target.NumField())
	for index := range target.NumField() {
		field := target.Field(index)
		tag := strings.Split(field.Tag.Get("msgpack"), ",")
		if tag[0] == "-" || field.Name == "_msgpack" {
			continue
		}
		if shouldInlineNumericField(field, tag[1:]) {
			embedded := field.Type
			for embedded.Kind() == reflect.Pointer {
				embedded = embedded.Elem()
			}
			fields = append(fields, numericStructFields(embedded)...)
			continue
		}
		if !field.IsExported() {
			continue
		}
		name := tag[0]
		if name == "" {
			name = field.Name
		}
		fields = append(fields, numericStructField{name: name, target: field.Type})
	}
	return fields
}

func shouldInlineNumericField(field reflect.StructField, options []string) bool {
	if !field.Anonymous || hasTagOption(options, "noinline") {
		return false
	}
	target := field.Type
	for target.Kind() == reflect.Pointer {
		target = target.Elem()
	}
	return target.Kind() == reflect.Struct
}

func hasTagOption(options []string, expected string) bool {
	for _, option := range options {
		if option == expected {
			return true
		}
	}
	return false
}

type numericMapEntry struct {
	key   any
	value any
}

type numericMap []numericMapEntry

func decodeNumericMap(decoder *msgpack.Decoder) (any, error) {
	size, err := decoder.DecodeMapLen()
	if err != nil {
		return nil, err
	}
	entries := make(numericMap, 0, size)
	for range size {
		key, err := decoder.DecodeInterface()
		if err != nil {
			return nil, err
		}
		value, err := decoder.DecodeInterface()
		if err != nil {
			return nil, err
		}
		entries = append(entries, numericMapEntry{key: key, value: value})
	}
	return entries, nil
}

func (mapping numericMap) valueByStringKey(name string) (any, bool) {
	for _, entry := range mapping {
		if key, ok := entry.key.(string); ok && key == name {
			return entry.value, true
		}
	}
	return nil, false
}

func integerValue(source any) (int64, bool) {
	value := reflect.ValueOf(source)
	switch value.Kind() {
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return value.Int(), true
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		unsigned := value.Uint()
		if unsigned <= math.MaxInt64 {
			return int64(unsigned), true
		}
	case reflect.Invalid, reflect.Bool, reflect.Uintptr, reflect.Float32, reflect.Float64, reflect.Complex64,
		reflect.Complex128, reflect.Array, reflect.Chan, reflect.Func, reflect.Interface, reflect.Map,
		reflect.Pointer, reflect.Slice, reflect.String, reflect.Struct, reflect.UnsafePointer:
		// Other values need no handling here.
	}
	return 0, false
}

func unsignedValue(source any) (uint64, bool) {
	value := reflect.ValueOf(source)
	switch value.Kind() {
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		return value.Uint(), true
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		signed := value.Int()
		if signed >= 0 {
			return uint64(signed), true
		}
	case reflect.Invalid, reflect.Bool, reflect.Uintptr, reflect.Float32, reflect.Float64, reflect.Complex64,
		reflect.Complex128, reflect.Array, reflect.Chan, reflect.Func, reflect.Interface, reflect.Map,
		reflect.Pointer, reflect.Slice, reflect.String, reflect.Struct, reflect.UnsafePointer:
		// Other values need no handling here.
	}
	return 0, false
}

func floatValue(source any) (float64, bool) {
	value := reflect.ValueOf(source)
	if value.Kind() == reflect.Float32 || value.Kind() == reflect.Float64 {
		return value.Float(), true
	}
	return 0, false
}

func wrap(kind wire.ErrorKind, op string, err error) error {
	return &wire.Error{Kind: kind, Format: wire.FormatMessagePack, Op: op, Err: err}
}
