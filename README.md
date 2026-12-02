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

`j y` is the last day you wrote notes, so on Monday it shows Friday.

A word that takes no text only counts as a command when it stands alone:
`j done with the migration` is logged, `j d 3` ticks todo 3.

Ticking a box by hand in the editor works too. The files are the only record,
`j ts` reads them every time.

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

## Shell setup

The shell reads the line before `j` does, so some characters need care.

zsh treats `?` and `*` as globs and stops with "no matches found". Add this to
`.zshrc`:

```zsh
alias j='noglob j'
```

PowerShell needs quotes around text with `#`, `$`, `;`, `(` or `@`. In every
shell an apostrophe opens a quote, so `j "don't forget"`.

## Build

```
./build dist     binaries for every machine into bin/dist
./run test       go test ./...
```

`./build dist` runs on Linux and writes `j-linux-amd64`, `j-darwin-arm64`,
`j-darwin-amd64` and `j-windows-amd64.exe`. Copy the one for the machine onto
its PATH as `j`, or `j.exe` on Windows.
