package graphemes

// controlStrings is a set of ANSI control string kinds. Kinds are grouped by
// terminator: if one has no terminator in the rest of the data, then neither
// does any later one of the same kind.
type controlStrings uint8

const (
	osc7Bit controlStrings = 1 << iota // ESC ]
	st7Bit                             // ESC P, X, ^, _ (DCS, SOS, PM, APC)
	osc8Bit                            // 0x9D
	st8Bit                             // 0x90, 0x98, 0x9E, 0x9F (DCS, SOS, PM, APC)
)

// controlString7Bit returns the kind of 7-bit control string introduced at the
// start of data, or 0 if none. data must start with ESC.
func controlString7Bit[T ~string | ~[]byte](data T) controlStrings {
	if len(data) < 2 {
		return 0
	}
	switch data[1] {
	case ']':
		return osc7Bit
	case 'P', 'X', '^', '_':
		return st7Bit
	}
	return 0
}

// controlString8Bit returns the kind of 8-bit control string introduced by b,
// or 0 if none.
func controlString8Bit(b byte) controlStrings {
	switch b {
	case 0x9D:
		return osc8Bit
	case 0x90, 0x98, 0x9E, 0x9F:
		return st8Bit
	}
	return 0
}

// escapeLength returns the length of the ANSI escape sequence at the current
// position, per the iterator's options. It returns 0 if there is none.
//
// Looking for a terminator can scan to the end of data, which would be quadratic
// if repeated for every introducer. So, we remember the kinds that were not
// terminated, and don't look again.
func (iter *Iterator[T]) escapeLength() int {
	data := iter.data[iter.pos:]

	var kind controlStrings // 0 for sequences that are not control strings
	var n int

	switch b := data[0]; {
	case iter.AnsiEscapeSequences && b == esc:
		kind = controlString7Bit(data)
		if iter.unterminated&kind == 0 {
			n = ansiEscapeLength(data)
		}
	case iter.AnsiEscapeSequences8Bit && b >= 0x80 && b <= 0x9F:
		kind = controlString8Bit(b)
		if iter.unterminated&kind == 0 {
			n = ansiEscapeLength8Bit(data)
		}
	}

	if n == 0 { // for a control string, this can only mean unterminated
		iter.unterminated |= kind
	}
	return n
}
