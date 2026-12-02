package main

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func writeDays(t *testing.T, dir string, files map[string]string) {
	t.Helper()
	for name, content := range files {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
}

func readDay(t *testing.T, dir, date string) string {
	t.Helper()
	data, err := os.ReadFile(dayPath(dir, date))
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

func TestParseArgs(t *testing.T) {
	tests := []struct {
		args []string
		want command
	}{
		{nil, command{action: actOpen}},
		{[]string{"fixed", "the", "bug?"}, command{action: actLog, text: "fixed the bug?"}},
		{[]string{"todo", "ask", "Ana"}, command{action: actTodo, text: "ask Ana"}},
		{[]string{"t", "ask", "Ana"}, command{action: actTodo, text: "ask Ana"}},
		{[]string{"t"}, command{action: actTodo}},
		{[]string{"l"}, command{action: actToday}},
		{[]string{"list"}, command{action: actToday}},
		{[]string{"l8", "again"}, command{action: actLog, text: "l8 again"}},
		{[]string{"list", "of", "issues", "sent"}, command{action: actLog, text: "list of issues sent"}},
		{[]string{"y"}, command{action: actYesterday}},
		{[]string{"yesterday"}, command{action: actYesterday}},
		{[]string{"y", "not"}, command{action: actLog, text: "y not"}},
		{[]string{"ts"}, command{action: actList}},
		{[]string{"todos"}, command{action: actList}},
		{[]string{"todos", "cleaned", "up"}, command{action: actLog, text: "todos cleaned up"}},
		{[]string{"d"}, command{action: actDone, pick: true}},
		{[]string{"done", "3"}, command{action: actDone, n: 3}},
		{[]string{"d", "0"}, command{action: actDone, n: 0}},
		{[]string{"done", "with", "the", "migration"}, command{action: actLog, text: "done with the migration"}},
		{[]string{"done", "it"}, command{action: actLog, text: "done it"}},
		{[]string{"--", "y"}, command{action: actLog, text: "y"}},
		{[]string{"--", "todo", "list", "cleanup"}, command{action: actLog, text: "todo list cleanup"}},
		{[]string{"--"}, command{action: actLog}},
		{[]string{"help"}, command{action: actHelp}},
		{[]string{"-h"}, command{action: actHelp}},
		{[]string{"help", "Ana", "move"}, command{action: actLog, text: "help Ana move"}},
		{[]string{"--version"}, command{action: actVersion}},
		{[]string{"--version", "bump"}, command{action: actLog, text: "--version bump"}},
	}
	for _, tt := range tests {
		if got := parseArgs(tt.args); got != tt.want {
			t.Errorf("parseArgs(%q) = %+v, want %+v", tt.args, got, tt.want)
		}
	}
}

func TestEntryText(t *testing.T) {
	if got := entryText("  two\nlines\r\n and\ttabs "); got != "two lines and tabs" {
		t.Errorf("entryText = %q", got)
	}
}

func TestLatestBefore(t *testing.T) {
	dir := t.TempDir()
	writeDays(t, dir, map[string]string{
		"2026-11-27.md": "", // a Friday
		"2026-12-01.md": "",
		"2026-12-02.md": "",
		"notes.md":      "",
		"2026-13-01.md": "",
		"2026-1-30.md":  "",
	})
	if err := os.Mkdir(filepath.Join(dir, "2026-11-30.md"), 0o755); err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		today, want string
		ok          bool
	}{
		{"2026-12-02", "2026-12-01", true},
		{"2026-11-30", "2026-11-27", true}, // Monday finds Friday
		{"2026-12-20", "2026-12-02", true}, // back from vacation
		{"2026-11-27", "", false},
	}
	for _, tt := range tests {
		got, ok, err := latestBefore(dir, tt.today)
		if err != nil || got != tt.want || ok != tt.ok {
			t.Errorf("latestBefore(%s) = %q, %v, %v, want %q, %v", tt.today, got, ok, err, tt.want, tt.ok)
		}
	}

	if _, ok, err := latestBefore(filepath.Join(dir, "missing"), "2026-12-02"); ok || err != nil {
		t.Errorf("latestBefore on a missing dir = %v, %v", ok, err)
	}
}

func TestAppendEntry(t *testing.T) {
	// A nested dir that does not exist yet, as on the first run
	dir := filepath.Join(t.TempDir(), "notes", "journal")
	for _, entry := range []string{"- deployed", todoMark + "ask Ana"} {
		if err := appendEntry(dir, "2026-12-02", entry); err != nil {
			t.Fatal(err)
		}
	}
	if got, want := readDay(t, dir, "2026-12-02"), "# 2026-12-02\n\n- deployed\n- [ ] ask Ana\n"; got != want {
		t.Errorf("new day = %q, want %q", got, want)
	}

	// Saved by hand without a final newline
	writeDays(t, dir, map[string]string{"2026-12-03.md": "# 2026-12-03\n\n- by hand"})
	if err := appendEntry(dir, "2026-12-03", "- appended"); err != nil {
		t.Fatal(err)
	}
	if got, want := readDay(t, dir, "2026-12-03"), "# 2026-12-03\n\n- by hand\n- appended\n"; got != want {
		t.Errorf("no final newline = %q, want %q", got, want)
	}
}

func TestEnsureDayKeepsContent(t *testing.T) {
	dir := t.TempDir()
	writeDays(t, dir, map[string]string{"2026-12-02.md": "# mine\n"})
	if _, err := ensureDay(dir, "2026-12-02"); err != nil {
		t.Fatal(err)
	}
	if got := readDay(t, dir, "2026-12-02"); got != "# mine\n" {
		t.Errorf("ensureDay changed an existing day to %q", got)
	}
}

func TestOpenTodos(t *testing.T) {
	dir := t.TempDir()
	writeDays(t, dir, map[string]string{
		"2026-11-28.md": "# 2026-11-28\r\n\r\n- [ ] windows line\r\n- [x] finished\r\n",
		"2026-12-01.md": "# 2026-12-01\n\n- log - [ ] not a todo\n  - [ ] indented\n- [ ]\n- [ ] last",
		"notes.md":      "- [ ] not a day\n",
	})
	got, err := openTodos(dir)
	if err != nil {
		t.Fatal(err)
	}
	want := []todo{
		{date: "2026-11-28", line: 2, text: "windows line"},
		{date: "2026-12-01", line: 3, text: "indented"},
		{date: "2026-12-01", line: 5, text: "last"},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("openTodos = %+v, want %+v", got, want)
	}
}

func TestComplete(t *testing.T) {
	dir := t.TempDir()
	before := "# 2026-11-28\r\n\r\n- [ ] first\r\n- [ ] second\r\n- note\r\n"
	writeDays(t, dir, map[string]string{"2026-11-28.md": before})
	todos, err := openTodos(dir)
	if err != nil {
		t.Fatal(err)
	}
	if err := complete(dir, todos[1]); err != nil {
		t.Fatal(err)
	}
	if got, want := readDay(t, dir, "2026-11-28"), "# 2026-11-28\r\n\r\n- [ ] first\r\n- [x] second\r\n- note\r\n"; got != want {
		t.Errorf("complete = %q, want %q", got, want)
	}

	// No temporary file is left behind
	entries, err := os.ReadDir(dir)
	if err != nil || len(entries) != 1 {
		t.Errorf("dir holds %d entries after complete, %v", len(entries), err)
	}

	// Already ticked by hand since the list was made
	if err := complete(dir, todos[1]); err == nil {
		t.Error("complete ticked a line that is no longer that todo")
	}
	// The file got shorter since the list was made
	if err := complete(dir, todo{date: "2026-11-28", line: 40, text: "first"}); err == nil {
		t.Error("complete accepted a line past the end of the file")
	}
}
