package shellsyntax

import (
	"errors"
	"fmt"
	"strings"

	"mvdan.cc/sh/v3/syntax"
)

var (
	ErrMalformedInput    = errors.New("malformed input")
	ErrUnsupportedSyntax = errors.New("unsupported shell syntax")
)

// Validate checks shell syntax without executing or expanding the input.
func Validate(input string) error {
	_, err := Parse(input)
	return err
}

// Parse validates a direct command and returns its literal argument tokens.
// It deliberately accepts only a small, expansion-free subset of Bash.
func Parse(input string) ([]string, error) {
	parser := syntax.NewParser(
		syntax.Variant(syntax.LangBash),
		syntax.KeepComments(true),
	)

	file, err := parser.Parse(strings.NewReader(input), "")
	if err != nil {
		// An incomplete here-document is still an unsupported redirect, not a
		// malformed direct command.
		if strings.Contains(err.Error(), "unclosed here-document") {
			return nil, unsupportedOperator("<<")
		}
		return nil, fmt.Errorf("%w: %v", ErrMalformedInput, err)
	}
	if hasOddTrailingBackslashes(input) {
		return nil, fmt.Errorf("%w: trailing backslash", ErrMalformedInput)
	}

	// Parse errors take precedence over the version-one multiline restriction.
	if strings.ContainsAny(input, "\r\n") {
		return nil, unsupportedOperator("newline")
	}

	if containsComment(file) {
		return nil, unsupportedFeature("comments")
	}

	if len(file.Stmts) == 0 {
		return nil, fmt.Errorf("%w: empty command", ErrMalformedInput)
	}

	for _, stmt := range file.Stmts {
		if stmt.Negated {
			return nil, unsupportedOperator("!")
		}
		if stmt.Coprocess {
			return nil, unsupportedOperator("|&")
		}
		if stmt.Background {
			return nil, unsupportedOperator("&")
		}
		if stmt.Semicolon.IsValid() {
			return nil, unsupportedOperator(";")
		}
		if len(stmt.Redirs) > 0 {
			return nil, unsupportedOperator(stmt.Redirs[0].Op.String())
		}
	}

	if len(file.Stmts) != 1 {
		return nil, unsupportedFeature("multiple commands")
	}

	stmt := file.Stmts[0]
	call, ok := stmt.Cmd.(*syntax.CallExpr)
	if !ok {
		if binary, ok := stmt.Cmd.(*syntax.BinaryCmd); ok {
			return nil, unsupportedOperator(binary.Op.String())
		}
		return nil, unsupportedFeature("compound commands")
	}

	if len(call.Assigns) > 0 {
		return nil, unsupportedFeature("environment assignments")
	}
	if len(call.Args) == 0 {
		return nil, fmt.Errorf("%w: empty command", ErrMalformedInput)
	}

	tokens := make([]string, 0, len(call.Args))
	for _, word := range call.Args {
		value, ok := literalWord(word)
		if !ok {
			return nil, unsupportedFeature("shell expansions")
		}
		tokens = append(tokens, value)
	}

	return tokens, nil
}

func literalWord(word *syntax.Word) (string, bool) {
	return literalParts(word.Parts, false)
}

func literalParts(parts []syntax.WordPart, quoted bool) (string, bool) {
	var value strings.Builder
	for _, part := range parts {
		switch part := part.(type) {
		case *syntax.Lit:
			for i := 0; i < len(part.Value); i++ {
				if part.Value[i] != '\\' {
					value.WriteByte(part.Value[i])
					continue
				}

				if i+1 == len(part.Value) {
					return "", false
				}
				next := part.Value[i+1]
				if !quoted || strings.ContainsRune("$`\"\\", rune(next)) {
					i++
					value.WriteByte(next)
				} else {
					value.WriteByte('\\')
				}
			}
		case *syntax.SglQuoted:
			if part.Dollar {
				return "", false
			}
			value.WriteString(part.Value)
		case *syntax.DblQuoted:
			if part.Dollar {
				return "", false
			}
			quotedValue, ok := literalParts(part.Parts, true)
			if !ok {
				return "", false
			}
			value.WriteString(quotedValue)
		default:
			return "", false
		}
	}
	return value.String(), true
}

func hasOddTrailingBackslashes(input string) bool {
	count := 0
	for i := len(input) - 1; i >= 0 && input[i] == '\\'; i-- {
		count++
	}
	return count%2 == 1
}

func containsComment(file *syntax.File) bool {
	found := false
	syntax.Walk(file, func(node syntax.Node) bool {
		if _, ok := node.(*syntax.Comment); ok {
			found = true
			return false
		}
		return !found
	})
	return found
}

func unsupportedOperator(operator string) error {
	return fmt.Errorf("%w: operator %q", ErrUnsupportedSyntax, operator)
}

func unsupportedFeature(feature string) error {
	return fmt.Errorf("%w: %s", ErrUnsupportedSyntax, feature)
}
