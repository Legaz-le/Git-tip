package shellsyntax

import (
	"errors"
	"strings"
	"testing"
)

func TestValidateAcceptsSafeInput(t *testing.T) {
	tests := []string{
		`git status`,
		`git commit -m "A && B"`,
		`git add 'file;name.txt'`,
		`git add file\ name.txt`,
		`git commit -m ""`,
		`git log \| cat`,
		`git commit -m '$(date)'`,
		"git commit -m '`date`'",
		`git commit -m "\$(date)"`,
	}

	for _, input := range tests {
		t.Run(input, func(t *testing.T) {
			if err := Validate(input); err != nil {
				t.Fatalf("Validate(%q) returned unexpected error: %v", input, err)
			}
		})
	}
}

func TestValidateRejectsUnsupportedSyntax(t *testing.T) {
	tests := []string{
		`git status; rm file`,
		`git status && rm file`,
		`git status || echo failed`,
		`git status &`,
		`git log | cat`,
		`git status > output.txt`,
		`git status >> output.txt`,
		`git status < input.txt`,
		`git status << EOF`,
		`$(git status)`,
		"git status `whoami`",
		`git commit -m "$(date)"`,
		"git commit -m \"`date`\"",
		"git status\nrm file",
		`bash -c git status && rm file`,
	}

	for _, input := range tests {
		t.Run(input, func(t *testing.T) {
			err := Validate(input)
			if !errors.Is(err, ErrUnsupportedSyntax) {
				t.Fatalf(
					"Validate(%q) error = %v; want ErrUnsupportedSyntax",
					input,
					err,
				)
			}
		})
	}
}

func TestValidateRejectsMalformedInput(t *testing.T) {
	tests := []string{
		`git commit -m "unfinished`,
		`git add 'unfinished`,
		`git add trailing\`,
	}

	for _, input := range tests {
		t.Run(input, func(t *testing.T) {
			err := Validate(input)
			if !errors.Is(err, ErrMalformedInput) {
				t.Fatalf(
					"Validate(%q) error = %v; want ErrMalformedInput",
					input,
					err,
				)
			}
		})
	}
}

func TestMalformedInputTakesPrecedence(t *testing.T) {
	tests := []string{
		`git status && "unfinished`,
		"git \\\n\"unfinished",
	}

	for _, input := range tests {
		t.Run(input, func(t *testing.T) {
			err := Validate(input)
			if !errors.Is(err, ErrMalformedInput) {
				t.Fatalf(
					"Validate(%q) error = %v; want ErrMalformedInput",
					input,
					err,
				)
			}
		})
	}
}

func TestValidateReportsCompleteOperator(t *testing.T) {
	tests := map[string]string{
		`git status && echo done`:   "&&",
		`git status || echo failed`: "||",
		`git status >> output.txt`:  ">>",
		`git status << EOF`:         "<<",
	}

	for input, operator := range tests {
		t.Run(operator, func(t *testing.T) {
			err := Validate(input)
			if !errors.Is(err, ErrUnsupportedSyntax) {
				t.Fatalf(
					"Validate(%q) error = %v; want ErrUnsupportedSyntax",
					input,
					err,
				)
			}
			if !strings.Contains(err.Error(), `"`+operator+`"`) {
				t.Fatalf(
					"Validate(%q) error = %q; want operator %q",
					input,
					err,
					operator,
				)
			}
		})
	}
}
