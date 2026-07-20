# GitTip Behaviour Contracts

## 1. Safety boundary

GitTip analyzes command text only.

GitTip must never:

- execute the entered command
- invoke a shell with the entered command
- use `eval`
- modify the entered command
- inspect repository state in version 1

## 2. Accepted input

Version 1 accepts one direct Git command:

```text
git [global-options] <subcommand> [options] [arguments]
```

Leading and trailing whitespace is allowed. The executable must be exactly
`git`.

Accepted examples:

```bash
git status
git -C ../repo status
git commit -m "fix login"
git reset --hard HEAD~1
```

Commands using another executable, including an absolute path to Git, are not
accepted in version 1.

## 3. Quoting and escaping

The lexer supports:

- unquoted arguments
- single-quoted arguments
- double-quoted arguments
- backslash-escaped characters
- empty quoted arguments

Quotes group text but are not part of the resulting token.

| Input | Expected tokens |
|---|---|
| `git status` | `git`, `status` |
| `git add "file name.txt"` | `git`, `add`, `file name.txt` |
| `git add file\ name.txt` | `git`, `add`, `file name.txt` |
| `git commit -m ""` | `git`, `commit`, `-m`, empty string |
| `git commit -m "A && B"` | `git`, `commit`, `-m`, `A && B` |

An unterminated quote or trailing unescaped backslash is invalid input and
returns exit code `2`.

GitTip does not perform variable expansion, command substitution, pathname
expansion, tilde expansion, or any other shell expansion.

Because their resulting argument values cannot be determined statically,
version 1 rejects parameter expansion, arithmetic expansion, command
substitution, process substitution, and ANSI-C or locale-translated quoting.
Quoted pathname patterns and tildes remain literal tokens for analysis; GitTip
does not expand them.

## 4. Unsupported shell syntax

GitTip rejects these active shell operators:

```text
;
&
&&
||
|
>
>>
<
<<
$(
`
newline
```

Shell control operators inside single or double quotes are ordinary argument
text. Command substitution using `$(` or backticks remains active inside
double quotes, so GitTip rejects it there. Operators inside single quotes or
escaped with a backslash are ordinary argument text. Newlines are rejected in
every quoting mode.

Version 1 also rejects comments, environment assignments before the command,
negated commands, subshells, compound commands, and other shell program forms.

| Input | Result |
|---|---|
| `git status && rm file` | Reject |
| `git log \| cat` | Accept |
| `git commit -m "A && B"` | Accept |
| `git add 'file;name.txt'` | Accept |
| `git commit -m '$(date)'` | Accept |
| `git commit -m "$(date)"` | Reject |
| ``git status `whoami` `` | Reject |
| `git status > output.txt` | Reject |

Unsupported shell syntax returns exit code `3`.

## 5. Git parsing

GitTip separates the input into:

- executable
- Git-global options
- subcommand
- subcommand options
- positional arguments

For this input:

```bash
git -C ../repo --no-pager log --oneline -5
```

the parsed representation is:

```text
Executable:     git
Global options: -C=../repo, --no-pager
Subcommand:     log
Options:        --oneline, -5
Arguments:      none
```

Version 1 recognizes these Git-global options:

```text
-C <path>
-c <name=value>
--no-pager
--paginate
--git-dir <path>
--git-dir=<path>
--work-tree <path>
--work-tree=<path>
--bare
```

A recognized option that requires a value is invalid when its value is
missing.

The `--` token ends option parsing. Every following token is an argument, even
when it begins with `-`. The parser preserves argument order.

## 6. Errors and exit codes

| Condition | Behaviour | Exit code |
|---|---|---:|
| Explanation generated | Render the requested explanation | 0 |
| Internal application failure | Render an internal error | 1 |
| Invalid CLI use or malformed input | Render a usage or input error | 2 |
| Unsupported shell syntax | Explain why the line was rejected | 3 |
| Executable is not exactly `git` | Report a non-Git command | 4 |
| Unsupported Git subcommand | Render a generic explanation | 5 |

When more than one error condition applies, GitTip evaluates them in this
order and returns the exit code for the first matching condition:

1. invalid CLI use
2. malformed quoting or escaping
3. unsupported shell syntax
4. executable is not exactly `git`
5. unsupported Git subcommand
6. explanation result

Internal application failures return exit code `1` whenever they occur.

For example, `bash -c git status && rm file` returns exit code `3` because
unsupported shell syntax is checked before the executable name.

An unsupported subcommand names the unsupported subcommand and suggests
running `git <subcommand> -h`. It must not claim specific effects or risk.

An unknown subcommand option does not prevent a base explanation when GitTip
still understands the command form. In that case GitTip:

- includes the option in `unsupportedOptions`
- sets `confidence` to `partial`
- adds a warning that the option may change the described behaviour
- returns exit code `0`

If an unknown option makes the command form ambiguous, GitTip must not claim
specific effects. It returns a partial generic explanation instead.

## 7. Confidence levels

- `high`: GitTip understands the command form and all significant options.
- `partial`: GitTip understands the base operation, but one or more options are
  unknown or ambiguous.
- `low`: GitTip only has a generic explanation for the subcommand.

GitTip must not report `high` confidence when `unsupportedOptions` is non-empty.

## 8. JSON contract

Every successful JSON explanation contains all fields shown below:

```json
{
  "schemaVersion": 1,
  "command": "git reset --hard HEAD~1",
  "summary": "Moves HEAD to another commit and updates the current branch when HEAD is attached.",
  "effects": [
    {
      "area": "working-tree",
      "description": "Resets tracked files to match the selected commit."
    }
  ],
  "risk": "danger",
  "riskMessage": "Uncommitted tracked changes and obstructing untracked paths may be permanently discarded.",
  "alternatives": [
    "Preserve needed changes before running the reset."
  ],
  "warnings": [],
  "unsupportedOptions": [],
  "confidence": "high"
}
```

`schemaVersion` is an integer. Version 1 always emits `1`.

`risk` must be one of:

```text
info
change
warning
danger
```

Fields are not omitted. Empty collections are encoded as `[]`, not `null`.
JSON property names and risk values are stable integration contracts.

## 9. Reset command contract

The target commit or tree-ish defaults to `HEAD`, including when a pathspec is
present. The default reset mode is `--mixed`. A pathspec changes which index
entries are reset; it does not change the default target.

For reset forms that move HEAD, GitTip describes the effect as follows:

- HEAD moves to the target commit.
- If HEAD is attached to a branch, that branch moves to the target commit.
- If HEAD is detached, no branch moves.

### `git reset HEAD~1`

- moves HEAD to `HEAD~1`
- moves the current branch to `HEAD~1` only when HEAD is attached
- resets the index to match `HEAD~1`
- preserves working-tree changes
- has risk `change`

### `git reset --soft HEAD~1`

- moves HEAD to `HEAD~1`
- moves the current branch to `HEAD~1` only when HEAD is attached
- preserves the index
- preserves the working tree
- has risk `warning` because it can rewrite local branch history when HEAD is
  attached

### `git reset --mixed HEAD~1`

- moves HEAD to `HEAD~1`
- moves the current branch to `HEAD~1` only when HEAD is attached
- resets the index to match `HEAD~1`
- preserves working-tree changes
- has risk `change`

### `git reset --hard HEAD~1`

- moves HEAD to `HEAD~1`
- moves the current branch to `HEAD~1` only when HEAD is attached
- resets the index to match `HEAD~1`
- resets tracked working-tree files to match `HEAD~1`
- may delete untracked files or directories that obstruct tracked paths being
  written
- has risk `danger`
- warns that uncommitted tracked changes and obstructing untracked paths may be
  permanently discarded
- suggests preserving needed changes before resetting

### `git reset HEAD -- file.txt`

- resets `file.txt` in the index to match `HEAD`
- does not move HEAD or any branch
- preserves the working-tree file
- has risk `change`

For reset forms not covered by version 1, GitTip returns a partial explanation
and must not claim that HEAD, the index, or working-tree files will definitely
change.
