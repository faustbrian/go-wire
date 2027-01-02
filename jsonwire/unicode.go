package jsonwire

import (
	"bytes"
	"encoding/binary"
	"encoding/hex"
	"unicode/utf16"
	"unicode/utf8"
)

// ValidUnicode reports whether payload is valid UTF-8 and its JSON Unicode
// escapes encode Unicode scalar values in both member names and strings.
// Use it before decoding to reject unpaired surrogates that encoding/json
// would replace with U+FFFD. Literal and escaped U+FFFD remain valid.
//
// The caller must bound the input and check JSON syntax separately. The scan
// borrows payload until return and uses linear time and constant space.
func ValidUnicode(payload []byte) bool {
	if !utf8.Valid(payload) {
		return false
	}

	for {
		index := bytes.IndexByte(payload, '\\')
		if index < 0 {
			return true
		}
		payload = payload[index:]
		if len(payload) < 2 {
			return false
		}
		if payload[1] != 'u' {
			// Consume both bytes so an escaped backslash cannot start an escape.
			payload = payload[2:]
			continue
		}

		unit, ok := unicodeEscape(payload)
		if !ok {
			return false
		}
		payload = payload[6:]
		if utf16.IsSurrogate(unit) {
			low, ok := unicodeEscape(payload)
			if !ok || utf16.DecodeRune(unit, low) == utf8.RuneError {
				return false
			}
			payload = payload[6:]
		}
	}
}

func unicodeEscape(payload []byte) (rune, bool) {
	if len(payload) < 6 || payload[0] != '\\' || payload[1] != 'u' {
		return 0, false
	}
	var unit [2]byte
	if _, err := hex.Decode(unit[:], payload[2:6]); err != nil {
		return 0, false
	}
	return rune(binary.BigEndian.Uint16(unit[:])), true
}
