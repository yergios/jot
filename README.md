# jot

A daily journal for the terminal. `j shipped the auth fix` writes a line to
today's notes and gets out of the way. Notes are plain markdown, one file per
day, so nvim, grep and git work on them as they are.

Works on Linux, macOS and Windows, in bash, zsh and PowerShell.

## Cheatsheet

| Command               | Does                                              |
| --------------------- | ------------------------------------------------- |
| `j <text>`            | Log a line for today                              |
| `j t <text>`          | Add a todo for today (`j todo`)                   |
| `j`                   | Open today's notes in the editor                  |
| `j l`                 | Print today's notes (`j list`)                    |
| `j y`                 | Print the latest notes before today (`j yesterday`) |
| `j ts`                | List open todos, oldest first (`j todos`)         |
| `j d <n>`             | Tick todo `n` of that list (`j done`)             |
| `j d`                 | Pick the todo to tick, with fzf when installed    |
| `j -- <text>`         | Log text that starts with one of the words above  |
| `j --version`         | Print the version                                 |

`j y` is the last day you wrote notes, so on Monday it shows Friday.

A word that takes no text only counts as a command when it stands alone:
`j done with the migration` is logged, `j d 3` ticks todo 3.

Ticking a box by hand in the editor works too. The files are the only record,
`j ts` reads them every time.

## Install

Download `j-<os>-<arch>` from the
[releases](https://github.com/yergios/jot/releases), rename it to `j` (`j.exe`
on Windows) and put it on your `PATH`. There are builds for Linux, macOS and
Windows, each for amd64 and arm64, and `SHA256SUMS` to check them against.

The binaries are not signed: on macOS run `xattr -d com.apple.quarantine j`
after downloading with a browser, on Windows SmartScreen warns once.

To build from source instead, clone the repository, run `./build release` and
copy `bin/release/j`. `go install` names the binary `jot`, which on macOS
clashes with the system's own `jot`.

### Shell setup

The shell reads the line before `j` does, so some characters need care.

zsh treats `?` and `*` as globs and stops with "no matches found". Add this to
`.zshrc`:

```zsh
alias j='noglob j'
```

PowerShell needs quotes around text with `#`, `$`, `;`, `(` or `@`. In every
shell an apostrophe opens a quote, so `j "don't forget"`.

## Notes

```
~/notes/journal/2026-12-02.md
```

```markdown
# 2026-12-02

- shipped the auth fix
- [ ] ask Ana about the migration window
- [x] renew cert
```

Set `J_DIR` to keep them elsewhere. The editor is `$VISUAL`, then `$EDITOR`,
then `nvim`.

## Build

```
./build release  optimized build into bin/release
./build dist     the release binaries and SHA256SUMS into bin/dist
./run test       go test ./...
```

Pushing a `v*` tag runs the tests on Linux, macOS and Windows, then publishes
`./build dist` as a release.
