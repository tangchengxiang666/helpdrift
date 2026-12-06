# helpdrift

[中文](README.zh-CN.md)

helpdrift compares the subcommands and flags written in a README (or other Markdown) with the `--help` text a CLI binary actually prints. When they disagree, it prints a report and exits non-zero so a CI job can fail.

It is a CI gate. It does not rewrite documentation, generate man pages, or lint links.

Author: Chengxiang Tang (唐承翔). License: [MIT](LICENSE).

## What it compares

Point it at a binary and a Markdown file or a directory of Markdown files. helpdrift runs `<binary> --help`, then `<binary> <subcommand> --help` for each direct subcommand, and reports two kinds of drift:

- Documented but missing from help
- In help but missing from docs

Only the root command and one level of subcommands are compared.

## Other tools with a similar name

This project compares documentation with a live binary's `--help` output.

[github.com/vickhunter/helpdrift](https://github.com/vickhunter/helpdrift) compares documentation claims with pull-request diffs. [logsafe](https://github.com/tangchengxiang666/logsafe) redacts logs. Lychee checks links. Those are different tools.

## Build

```shell
git clone https://github.com/tangchengxiang666/helpdrift.git
cd helpdrift
go build -o helpdrift .
```

The module path is `github.com/tangchengxiang666/helpdrift`. This repository does not publish release artifacts.

## Usage

```bash
helpdrift --version
helpdrift -v
helpdrift check --binary ./mycli --docs README.md --ignore .helpdriftignore --format json --command-name mycli --timeout 5s
helpdrift check -b ./mycli -d README.md -i .helpdriftignore
./helpdrift check --binary ./mycli --docs ./docs

--help
-h
```

| Flag | Command | Meaning |
| --- | --- | --- |
| `--binary`, `-b` | `check` | Path to the CLI binary to inspect. Required. |
| `--docs`, `-d` | `check` | Markdown file, or a directory scanned for `.md` and `.markdown` files. Required. |
| `--ignore`, `-i` | `check` | Ignore file. Optional. |
| `--format` | `check` | `text` (default) or `json`. |
| `--command-name` | `check` | Name to look for in the docs. Defaults to the binary's base name. |
| `--timeout` | `check` | Timeout for each help invocation. Default `5s`. |
| `--version`, `-v` | root | Print the version. |
| `--help`, `-h` | every command | Show help. |

There is no version subcommand. `--version` and `-v` belong to the root command. The version line is the command name, the word version, and 0.1.0.

## Exit status

| Status | Meaning |
| --- | --- |
| 0 | No drift. |
| 1 | Drift. The report is on stdout. |
| 2 | Usage or runtime error. The message is on stderr. |

## How docs are read

helpdrift does not build a Markdown AST. It records claims from:

- A line or inline code span that invokes the command. The token may be the bare name, `./name`, or a path whose base name is the command. The subcommand counts only when it is the next token. Flags after that subcommand belong to it. Flags on a line whose first argument is already a flag belong to the root command.
- Flag-only lines inside a usage fence (`bash`, `sh`, `shell`, `console`, `zsh`, `usage`, `text`, or a fence with no language). A blank line clears the current command, so the following flags are bare: they count as documented for every command.
- Inline code that is only a flag, such as `--binary`. That flag is bare.

Fences with any other language are ignored, so JSON samples and command output can sit in the README. Shell comments are ignored. Placeholders such as `[command]` and `[flags]` are not subcommands. Clustered short flags like `-abc` are not split. A build line such as `go build -o helpdrift .` is not a helpdrift invocation, because the name is an argument of another command.

A directory docs path is walked recursively. Hidden directories, `vendor`, and `node_modules` are skipped. A path that is a file is read as Markdown whatever its extension is.

## How help is read

helpdrift executes the binary. It does not scrape source code. It accepts help from stdout, or from stderr when stdout is empty, including when the process exits non-zero but the text still looks like help.

Headings it understands include `Usage`, `Commands`, `Available Commands`, `Flags`, `Options`, `Global Flags`, and `Optional arguments`. Flags are taken from the flag column (the text before a gap of two spaces), so a mention inside the description is not a new flag. Subcommand names are the first token of indented lines in a command section.

On a subcommand, flags under `Global Flags` or `Global Options` are satisfied when the root command documents them. A bare documented flag satisfies every command.

## Ignore file

Real `--help` text varies, and Cobra adds commands that a README often leaves out. Put one entry per line. `#` starts a comment.

```ignore
# Every command
--help
-h

# Root only. "root" or the binary name both mean the root command.
root:-v

# One subcommand
check:--timeout

# Drop a subcommand from the comparison entirely
completion
help
```

This repository's [`.helpdriftignore`](.helpdriftignore) lists the Cobra `help` and `completion` commands. They show up in `--help` and are not part of the documented surface.

## Output

Text:

```output
helpdrift: drift detected

sync
  documented but missing from help:
    --nope
  in help but missing from docs:
    --extra

documented-only: 1
help-only: 1
```

No drift prints `helpdrift: no drift detected`.

JSON uses the same facts:

```json
{
  "binary": "./mycli",
  "docs": "README.md",
  "command": "mycli",
  "drift": true,
  "counts": { "docsOnly": 1, "helpOnly": 1 },
  "issues": [
    { "command": "sync", "kind": "docs_only_flag", "name": "--nope" },
    { "command": "sync", "kind": "help_only_flag", "name": "--extra" }
  ]
}
```

`kind` is one of `docs_only_flag`, `help_only_flag`, `docs_only_subcommand`, or `help_only_subcommand`. The root command is reported as `root`.

## Limitations

- One level of subcommands. Nested commands are not compared.
- No semantic Markdown model and no semantic model of help text. Unusual layouts need an ignore entry.
- The subcommand has to be the first argument on the line. `tool --config file sync` does not record `sync`.
- Continuation lines keep the command from the previous line until a blank line.
- helpdrift never edits the docs it reads.

## Development

See [CONTRIBUTING.md](CONTRIBUTING.md). `go test ./...` covers a matching fixture, docs-only flags, help-only flags, subcommands, and the ignore file. CI also runs this binary against this README and [README.zh-CN.md](README.zh-CN.md).
