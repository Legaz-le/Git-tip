package shellsyntax

import (
	"errors"
	"fmt"
)

var (
	ErrMalformedInput    = errors.New("malformed input")
	ErrUnsupportedSyntax = errors.New("unsupported shell syntax")
)

type quoteMode byte

const (
	unquoted quoteMode = iota
	singleQuoted
	doubleQuoted
)

// Validate checks shell syntax without executing or expanding the input.
func Validate(input string) error {
	mode := unquoted
	escaped := false
	unsupported := ""

	recordUnsupported := func(operator string) {
		if unsupported == "" {
			unsupported = operator
		}
	}

	for i := 0; i < len(input); i++ {
		ch := input[i]

		// Version 1 rejects multiline input in every quoting mode.
		if ch == '\n' || ch == '\r' {
			recordUnsupported("newline")
			escaped = false
			continue
		}

		if escaped {
			escaped = false
			continue
		}

		switch mode {
		case singleQuoted:
			if ch == '\'' {
				mode = unquoted
			}

		case doubleQuoted:
			switch ch {
			case '\\':
				escaped = true
			case '"':
				mode = unquoted
			case '`':
				recordUnsupported("`")
			case '$':
				if i+1 < len(input) && input[i+1] == '(' {
					recordUnsupported("$(")
				}
			}

		case unquoted:
			switch ch {
			case '\\':
				escaped = true
			case '\'':
				mode = singleQuoted
			case '"':
				mode = doubleQuoted
			case ';', '`':
				recordUnsupported(string(ch))
			case '&':
				if i+1 < len(input) && input[i+1] == '&' {
					recordUnsupported("&&")
				} else {
					recordUnsupported("&")
				}
			case '|':
				if i+1 < len(input) && input[i+1] == '|' {
					recordUnsupported("||")
				} else {
					recordUnsupported("|")
				}
			case '>':
				if i+1 < len(input) && input[i+1] == '>' {
					recordUnsupported(">>")
				} else {
					recordUnsupported(">")
				}
			case '<':
				if i+1 < len(input) && input[i+1] == '<' {
					recordUnsupported("<<")
				} else {
					recordUnsupported("<")
				}
			case '$':
				if i+1 < len(input) && input[i+1] == '(' {
					recordUnsupported("$(")
				}
			}
		}
	}

	// Malformed input has precedence over unsupported operators.
	if escaped {
		return fmt.Errorf("%w: trailing backslash", ErrMalformedInput)
	}

	switch mode {
	case singleQuoted:
		return fmt.Errorf("%w: unterminated single quote", ErrMalformedInput)
	case doubleQuoted:
		return fmt.Errorf("%w: unterminated double quote", ErrMalformedInput)
	}

	if unsupported != "" {
		return fmt.Errorf("%w: operator %q", ErrUnsupportedSyntax, unsupported)
	}

	return nil
}
