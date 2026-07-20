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
		`git add '*.go'`,
		`git add foo#bar`,
		`git commit -m "# not a comment"`,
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
		`git status # comment`,
		`NAME=value git status`,
		`git add "$HOME/file"`,
		`git add $((1 + 1))`,
		`git add <(printf example)`,
		`(git status)`,
		`! git status`,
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

func TestParseReturnsLiteralTokens(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  []string
	}{
		{
			name:  "plain words",
			input: `git status`,
			want:  []string{"git", "status"},
		},
		{
			name:  "quoted spaces",
			input: `git commit -m "fix login"`,
			want:  []string{"git", "commit", "-m", "fix login"},
		},
		{
			name:  "escaped space",
			input: `git add file\ name.txt`,
			want:  []string{"git", "add", "file name.txt"},
		},
		{
			name:  "empty argument",
			input: `git commit -m ""`,
			want:  []string{"git", "commit", "-m", ""},
		},
		{
			name:  "adjacent parts",
			input: `git add pre"middle"post`,
			want:  []string{"git", "add", "premiddlepost"},
		},
		{
			name:  "escaped backslash",
			input: `git add path\\`,
			want:  []string{"git", "add", `path\`},
		},
		{
			name:  "escaped quote in double quotes",
			input: `git commit -m "say \"hello\""`,
			want:  []string{"git", "commit", "-m", `say "hello"`},
		},
		{
			name:  "escaped backslash in double quotes",
			input: `git add "path\\name"`,
			want:  []string{"git", "add", `path\name`},
		},
		{
			name:  "option value with quoted part",
			input: `git log --format="%h %s"`,
			want:  []string{"git", "log", "--format=%h %s"},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got, err := Parse(test.input)
			if err != nil {
				t.Fatalf("Parse(%q) returned unexpected error: %v", test.input, err)
			}
			if len(got) != len(test.want) {
				t.Fatalf("Parse(%q) = %#v; want %#v", test.input, got, test.want)
			}
			for i := range test.want {
				if got[i] != test.want[i] {
					t.Fatalf("Parse(%q) = %#v; want %#v", test.input, got, test.want)
				}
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
