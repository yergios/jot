package main

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

// dateLayout names the daily files. Its string order is also date order, so
// comparing names compares days.
const dateLayout = "2006-01-02"

const todoMark = "- [ ] "

type action int

const (
	actOpen action = iota
	actLog
	actTodo
	actToday
	actYesterday
	actList
	actDone
	actHelp
	actVersion
)

type command struct {
	action action
	text   string // actLog and actTodo
	n      int    // actDone, the todo's number in the list
	pick   bool   // actDone without a number, the user picks one
}

// parseArgs maps the arguments to a command. A word that takes no text is a
// command only when the argument count fits it, so `j done with the
// migration` is logged instead of failing as a bad `done`.
func parseArgs(args []string) command {
	if len(args) == 0 {
		return command{action: actOpen}
	}
	switch args[0] {
	case "--":
		return command{action: actLog, text: strings.Join(args[1:], " ")}
	case "todo", "t":
		return command{action: actTodo, text: strings.Join(args[1:], " ")}
	case "list", "l":
		if len(args) == 1 {
			return command{action: actToday}
		}
	case "yesterday", "y":
		if len(args) == 1 {
			return command{action: actYesterday}
		}
	case "todos", "ts":
		if len(args) == 1 {
			return command{action: actList}
		}
	case "done", "d":
		if len(args) == 1 {
			return command{action: actDone, pick: true}
		}
		if len(args) == 2 {
			if n, err := strconv.Atoi(args[1]); err == nil {
				return command{action: actDone, n: n}
			}
		}
	case "help", "-h", "--help":
		if len(args) == 1 {
			return command{action: actHelp}
		}
	case "--version":
		if len(args) == 1 {
			return command{action: actVersion}
		}
	}
	return command{action: actLog, text: strings.Join(args, " ")}
}

// entryText puts the text on one line, since every entry is one list item.
func entryText(s string) string {
	return strings.Join(strings.Fields(s), " ")
}

func dayPath(dir, date string) string {
	return filepath.Join(dir, date+".md")
}

// days returns the dates of the daily files in dir, oldest first. Other files
// are left alone, and a missing dir has no days yet.
func days(dir string) ([]string, error) {
	entries, err := os.ReadDir(dir)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var dates []string
	// ReadDir sorts by name, which for YYYY-MM-DD.md is by date
	for _, e := range entries {
		date, ok := strings.CutSuffix(e.Name(), ".md")
		if !ok || e.IsDir() {
			continue
		}
		// Round trip, because Parse alone accepts some names Format never writes
		if t, err := time.Parse(dateLayout, date); err != nil || t.Format(dateLayout) != date {
			continue
		}
		dates = append(dates, date)
	}
	return dates, nil
}

// latestBefore returns the last day with notes before today. After a weekend
// or a vacation that is the last day worked, not the calendar's yesterday.
func latestBefore(dir, today string) (string, bool, error) {
	dates, err := days(dir)
	if err != nil {
		return "", false, err
	}
	for i := len(dates) - 1; i >= 0; i-- {
		if dates[i] < today {
			return dates[i], true, nil
		}
	}
	return "", false, nil
}

// ensureDay creates the day's file with its heading if it is missing and
// returns its path.
func ensureDay(dir, date string) (string, error) {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	path := dayPath(dir, date)
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
	if errors.Is(err, fs.ErrExist) {
		return path, nil
	}
	if err != nil {
		return "", err
	}
	_, err = fmt.Fprintf(f, "# %s\n\n", date)
	return path, errors.Join(err, f.Close())
}

// appendEntry adds one line to the end of the day's file.
func appendEntry(dir, date, entry string) error {
	path, err := ensureDay(dir, date)
	if err != nil {
		return err
	}
	f, err := os.OpenFile(path, os.O_RDWR|os.O_APPEND, 0)
	if err != nil {
		return err
	}
	info, err := f.Stat()
	if err != nil {
		return errors.Join(err, f.Close())
	}
	var buf []byte
	// A hand edit can leave the last line without a newline, and the entry
	// must not join it
	if info.Size() > 0 {
		last := make([]byte, 1)
		if _, err := f.ReadAt(last, info.Size()-1); err != nil {
			return errors.Join(err, f.Close())
		}
		if last[0] != '\n' {
			buf = append(buf, '\n')
		}
	}
	buf = append(buf, entry...)
	buf = append(buf, '\n')
	_, err = f.Write(buf)
	return errors.Join(err, f.Close())
}

type todo struct {
	date string
	line int // index of the line in the day's file
	text string
}

// openTodos lists the unchecked items of every day, oldest first. The files
// are the only record, so a box ticked by hand drops out of the list too.
func openTodos(dir string) ([]todo, error) {
	dates, err := days(dir)
	if err != nil {
		return nil, err
	}
	var todos []todo
	for _, date := range dates {
		data, err := os.ReadFile(dayPath(dir, date))
		if err != nil {
			return nil, err
		}
		for i, line := range strings.Split(string(data), "\n") {
			if text, ok := todoText(line); ok {
				todos = append(todos, todo{date: date, line: i, text: text})
			}
		}
	}
	return todos, nil
}

// todoText returns the text of an unchecked item. It allows indentation and
// the \r of a file saved with Windows line endings.
func todoText(line string) (string, bool) {
	rest, ok := strings.CutPrefix(strings.TrimLeft(line, " \t"), todoMark)
	if !ok {
		return "", false
	}
	return strings.TrimSpace(rest), true
}

// complete ticks the todo's box. Every other byte of the file stays as it
// was, line endings included.
func complete(dir string, t todo) error {
	path := dayPath(dir, t.date)
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	lines := strings.Split(string(data), "\n")
	// The list was built moments ago, but an editor may have saved since
	if t.line >= len(lines) {
		return fmt.Errorf("%s changed since the todos were listed", path)
	}
	if text, ok := todoText(lines[t.line]); !ok || text != t.text {
		return fmt.Errorf("%s changed since the todos were listed", path)
	}
	lines[t.line] = strings.Replace(lines[t.line], "[ ]", "[x]", 1)
	return replaceFile(path, []byte(strings.Join(lines, "\n")))
}

// replaceFile writes through a temporary file in the same folder, so a crash
// leaves either the old file or the new one, never half of one.
func replaceFile(path string, data []byte) error {
	info, err := os.Stat(path)
	if err != nil {
		return err
	}
	tmp, err := os.CreateTemp(filepath.Dir(path), ".j-*.tmp")
	if err != nil {
		return err
	}
	name := tmp.Name()
	_, err = tmp.Write(data)
	err = errors.Join(err, tmp.Close())
	if err == nil {
		err = os.Chmod(name, info.Mode().Perm())
	}
	if err == nil {
		err = os.Rename(name, path)
	}
	if err != nil {
		os.Remove(name)
	}
	return err
}
