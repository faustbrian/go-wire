package jsonwire

import (
	"bytes"
	"encoding/json"
	"errors"
)

// Member is one occurrence of an object name and its original JSON value.
// Name is decoded; Value owns its bytes and excludes surrounding whitespace.
type Member struct {
	Name  string
	Value json.RawMessage
}

// ObjectMembers accepts exactly one object under Validate's byte, UTF-8,
// duplicate and structural rules. It returns immediate members in input order,
// including repeated names unless DisallowDuplicateNames was requested.
// Nested values remain raw. As in Validate, UseNumber and DisallowUnknownFields
// have no effect. Input is borrowed until return. No partial result is returned
// on failure. A valid non-object matches wire.ErrValidation.
func ObjectMembers(payload []byte, options DecodeOptions) ([]Member, error) {
	payload, err := admit(bytes.NewReader(payload), options, "validate")
	if err != nil {
		return nil, err
	}
	// A complete syntax check preserves the document depth limit across
	// RawMessage boundaries. Walk nested tokens only for structural policies
	// or to report the original diagnostic for malformed input.
	if options.needsStructure() || !json.Valid(payload) {
		if err := validationStructure(payload, options); err != nil {
			return nil, err
		}
	}

	decoder := json.NewDecoder(bytes.NewReader(payload))
	decoder.UseNumber()
	first, err := decoder.Token()
	if err != nil {
		return nil, decodeError(err)
	}
	if first != json.Delim('{') {
		return nil, validationError("decode", errors.New("expected a JSON object"))
	}

	members := make([]Member, 0)
	for decoder.More() {
		key, err := decoder.Token()
		if err != nil {
			return nil, decodeError(err)
		}
		name, ok := key.(string)
		if !ok {
			return nil, validationError("decode", errors.New("expected a JSON object name"))
		}
		var value json.RawMessage
		if err := decoder.Decode(&value); err != nil {
			return nil, decodeError(err)
		}
		members = append(members, Member{Name: name, Value: value})
	}
	return members, nil
}
