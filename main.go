// Command j is a daily journal: one markdown file per day, with log lines and
// todos appended straight from the shell.
package main

import (
	"bufio"
	"bytes"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"runtime/debug"
	"strconv"
	"strings"
	"time"
)

// Set by the release build with -ldflags "-X main.version=..."
var version = "dev"

const usage = `Usage:
  j                  open today's notes in the editor
  j <text>           log a line for today
  j todo|t <text>    add a todo for today
  j list|l           print today's notes
  j yesterday|y      print the latest notes before today
  j todos|ts         list open todos, oldest first
  j done|d <n>       tick todo n of that list
  j done|d           pick the todo to tick, with fzf when installed
  j -- <text>        log text that starts with one of the words above
  j --version        print the version

Notes live in $J_DIR, by default ~/notes/journal. The editor is $VISUAL,
then $EDITOR, then nvim.
`

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "j:", err)
		os.Exit(1)
	}
}

func run(args []string) error {
	cmd := parseArgs(args)
	switch cmd.action {
	case actHelp:
		fmt.Print(usage)
		return nil
	case actVersion:
		fmt.Println("j", versionString())
		return nil
	}
	dir, err := notesDir()
	if err != nil {
		return err
	}
	// Local time, so late-evening notes land in today's file, not tomorrow's
	today := time.Now().Format(dateLayout)

	switch cmd.action {
	case actOpen:
		path, err := ensureDay(dir, today)
		if err != nil {
			return err
		}
		return openEditor(path)

	case actLog, actTodo:
		text := entryText(cmd.text)
		if text == "" {
			return errors.New("nothing to write, see j help")
		}
		entry := "- " + text
		if cmd.action == actTodo {
			entry = todoMark + text
		}
		return appendEntry(dir, today, entry)

	case actToday:
		data, err := os.ReadFile(dayPath(dir, today))
		// Reading never creates the day, only writing does
		if errors.Is(err, fs.ErrNotExist) {
			fmt.Println("no notes today")
			return nil
		}
		if err != nil {
			return err
		}
		_, err = os.Stdout.Write(data)
		return err

	case actYesterday:
		date, ok, err := latestBefore(dir, today)
		if err != nil {
			return err
		}
		if !ok {
			fmt.Println("no notes before today")
			return nil
		}
		data, err := os.ReadFile(dayPath(dir, date))
		if err != nil {
			return err
		}
		_, err = os.Stdout.Write(data)
		return err

	case actList:
		todos, err := openTodos(dir)
		if err != nil {
			return err
		}
		if len(todos) == 0 {
			fmt.Println("no open todos")
			return nil
		}
		printTodos(os.Stdout, todos)
		return nil

	case actDone:
		todos, err := openTodos(dir)
		if err != nil {
			return err
		}
		if len(todos) == 0 {
			fmt.Println("no open todos")
			return nil
		}
		n := cmd.n
		if cmd.pick {
			n, err = pickTodo(todos)
			if err != nil || n == 0 {
				return err
			}
		}
		if n < 1 || n > len(todos) {
			return fmt.Errorf("no todo %d, the list has 1 to %d", n, len(todos))
		}
		t := todos[n-1]
		if err := complete(dir, t); err != nil {
			return err
		}
		// Shows exactly what was ticked, so a wrong number is caught at once
		fmt.Printf("[x] %s (%s)\n", t.text, t.date)
		return nil
	}
	return nil
}

// versionString falls back to the module version, which go build sets from
// the git checkout
func versionString() string {
	if version != "dev" {
		return version
	}
	if info, ok := debug.ReadBuildInfo(); ok && info.Main.Version != "" && info.Main.Version != "(devel)" {
		return info.Main.Version
	}
	return version
}

func notesDir() (string, error) {
	if dir := os.Getenv("J_DIR"); dir != "" {
		return dir, nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, "notes", "journal"), nil
}

func printTodos(w io.Writer, todos []todo) {
	width := len(strconv.Itoa(len(todos)))
	for i, t := range todos {
		fmt.Fprintf(w, "%*d  %s  %s\n", width, i+1, t.date, t.text)
	}
}

// pickTodo asks which todo to tick and returns its number, or 0 when none is
// picked. fzf is optional, so a machine without it gets a plain prompt.
func pickTodo(todos []todo) (int, error) {
	var list bytes.Buffer
	printTodos(&list, todos)

	var answer string
	if _, err := exec.LookPath("fzf"); err == nil {
		fzf := exec.Command("fzf", "--prompt=done> ")
		fzf.Stdin = &list
		fzf.Stderr = os.Stderr
		out, err := fzf.Output()
		var exit *exec.ExitError
		// 1 is no match and 130 is Esc or Ctrl-C, both mean nothing picked
		if errors.As(err, &exit) && (exit.ExitCode() == 1 || exit.ExitCode() == 130) {
			return 0, nil
		}
		if err != nil {
			return 0, fmt.Errorf("fzf: %w", err)
		}
		answer = string(out)
	} else {
		os.Stdout.Write(list.Bytes())
		fmt.Print("number: ")
		line, err := bufio.NewReader(os.Stdin).ReadString('\n')
		if err != nil && !errors.Is(err, io.EOF) {
			return 0, err
		}
		answer = line
	}

	// The number leads the line in both cases
	fields := strings.Fields(answer)
	if len(fields) == 0 {
		return 0, nil
	}
	n, err := strconv.Atoi(fields[0])
	if err != nil {
		return 0, fmt.Errorf("not a todo number: %s", fields[0])
	}
	return n, nil
}

// openEditor follows the same order as quick: $VISUAL, then $EDITOR. Either
// may carry arguments, such as "code -w".
func openEditor(path string) error {
	editor := strings.Fields(os.Getenv("VISUAL"))
	if len(editor) == 0 {
		editor = strings.Fields(os.Getenv("EDITOR"))
	}
	if len(editor) == 0 {
		editor = []string{"nvim"}
	}
	c := exec.Command(editor[0], append(editor[1:], path)...)
	c.Stdin, c.Stdout, c.Stderr = os.Stdin, os.Stdout, os.Stderr
	return c.Run()
}
