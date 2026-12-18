package core

import (
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strconv"
	"strings"
	"testing"
)

func TestDiscoverPackageScripts(t *testing.T) {
	tests := []struct {
		name    string
		pkg     string
		locks   []string
		runner  string
		want    []Task
		wantErr bool
	}{
		{
			name: "scripts sorted, npm by default",
			pkg:  `{"scripts": {"test": "go test ./...", "build": "go build ./..."}}`,
			want: []Task{
				{Source: "package.json", Name: "build", Desc: "go build ./...", Args: []string{"npm", "run", "build"}},
				{Source: "package.json", Name: "test", Desc: "go test ./...", Args: []string{"npm", "run", "test"}},
			},
		},
		{
			name: "packageManager field wins",
			pkg:  `{"scripts": {"dev": "vite"}, "packageManager": "bun@1.2.3"}`,
			want: []Task{
				{Source: "package.json", Name: "dev", Desc: "vite", Args: []string{"bun", "run", "dev"}},
			},
		},
		{
			name: "bare packageManager field wins",
			pkg:  `{"scripts": {"dev": "vite"}, "packageManager": "yarn"}`,
			want: []Task{
				{Source: "package.json", Name: "dev", Desc: "vite", Args: []string{"yarn", "run", "dev"}},
			},
		},
		{
			name:  "lock file decides",
			pkg:   `{"scripts": {"dev": "vite"}}`,
			locks: []string{"pnpm-lock.yaml"},
			want: []Task{
				{Source: "package.json", Name: "dev", Desc: "vite", Args: []string{"pnpm", "run", "dev"}},
			},
		},
		{
			name:  "yarn lock file",
			pkg:   `{"scripts": {"dev": "vite"}}`,
			locks: []string{"yarn.lock"},
			want: []Task{
				{Source: "package.json", Name: "dev", Desc: "vite", Args: []string{"yarn", "run", "dev"}},
			},
		},
		{
			name:   "rc package_manager wins over the lock file",
			pkg:    `{"scripts": {"dev": "vite"}}`,
			locks:  []string{"pnpm-lock.yaml"},
			runner: "bun",
			want: []Task{
				{Source: "package.json", Name: "dev", Desc: "vite", Args: []string{"bun", "run", "dev"}},
			},
		},
		{
			name:    "empty file keeps the parse warning",
			pkg:     "",
			wantErr: true,
		},
		{
			name: "package.json without scripts",
			pkg:  `{"name": "no-scripts"}`,
			want: nil,
		},
		{
			name: "package.json with an empty scripts table",
			pkg:  `{"scripts": {}}`,
			want: nil,
		},
		{
			name:    "broken json",
			pkg:     `{"scripts": `,
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			writeFile(t, dir, "package.json", tt.pkg)
			for _, lock := range tt.locks {
				writeFile(t, dir, lock, "")
			}

			// The package-level seam defaults the package manager setting to
			// empty, so this test sets the rc setting on the discovery state
			// directly, the way Discover does.
			d := newDiscovery(osFiles{}, dir)
			d.packageManager = tt.runner
			got, warn := d.discoverSource(packageJSONSource())
			if tt.wantErr {
				if warn == nil {
					t.Fatal("discoverSource() succeeded, want error")
				}
				if !strings.Contains(warn.Error(), "package.json") {
					t.Errorf("error = %q, want it to mention package.json", warn)
				}
				return
			}
			if warn != nil {
				t.Fatalf("discoverSource() error = %v", warn)
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("discoverSource() = %+v, want %+v", got, tt.want)
			}
		})
	}
}

func TestDiscoverPackageScriptsMissingFile(t *testing.T) {
	got, warn := discoverSource(osFiles{}, packageJSONSource(), t.TempDir())
	if warn != nil || got != nil {
		t.Errorf("discoverSource() on an empty dir = %v, %v; want nil, nil", got, warn)
	}
}

const makefileFixture = `# Variables
NAME := app

.PHONY: all build clean

## build: Build the application
build: bin/$(NAME)

## test - Run the tests
test:
	go test ./...

clean:
	rm -rf bin

%.o: %.c
	cc -c $<

# A comment describing run
run: build
	./bin/$(NAME)
`

func TestParseMakeTargets(t *testing.T) {
	want := []Task{
		{Name: "build", Desc: "Build the application", Args: []string{"make", "build"}},
		{Name: "test", Desc: "Run the tests", Args: []string{"make", "test"}},
		{Name: "clean", Desc: "", Args: []string{"make", "clean"}},
		{Name: "run", Desc: "A comment describing run", Args: []string{"make", "run"}},
	}

	got := parseMakeTargets([]byte(makefileFixture))
	if !reflect.DeepEqual(got, want) {
		t.Errorf("parseMakeTargets() = %+v, want %+v", got, want)
	}
}

func TestParseMakeTargetsDeduplicates(t *testing.T) {
	got := parseMakeTargets([]byte("build:\n\techo one\n\nbuild:\n\techo two\n"))
	if len(got) != 1 || got[0].Name != "build" {
		t.Errorf("parseMakeTargets() = %+v, want a single build task", got)
	}
}

// TestDiscoverTaskfileOfThisRepo runs the source over the Taskfile of this
// project, which is the build entry point of the repository. Every task that a
// contributor types must reach the picker with its description.
func TestDiscoverTaskfileOfThisRepo(t *testing.T) {
	tasks, warn := discoverSource(osFiles{}, taskfileSource(), "../..")
	if warn != nil {
		t.Fatalf("discoverSource() error = %v", warn)
	}

	byName := map[string]Task{}
	for _, task := range tasks {
		byName[task.Name] = task
	}
	for _, name := range []string{
		"default", "all", "build", "bind", "bind-bash", "install", "run",
		"test", "fmt", "lint", "tidy", "clean", "help",
	} {
		if _, ok := byName[name]; !ok {
			t.Errorf("task %q not found in this repo's Taskfile, got %v", name, tasks)
		}
	}
	if got := byName["build"].Source; got != "Taskfile.yml" {
		t.Errorf("build source = %q, want Taskfile.yml", got)
	}
	const wantDesc = "Build bin/wtr"
	if got := byName["build"].Desc; got != wantDesc {
		t.Errorf("build description = %q, want %q", got, wantDesc)
	}
	if got := byName["build"].Args; !reflect.DeepEqual(got, []string{"task", "build"}) {
		t.Errorf("build args = %v, want [task build]", got)
	}
}

// TestDiscoverSourceFirstFileWins pins the preference between candidate files.
// The parser reads and shows the first name in source.Files that exists. The
// fixtures avoid names that differ only by case, because such names collide on
// the case-insensitive filesystem of macOS.
func TestDiscoverSourceFirstFileWins(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, dir, "GNUmakefile", "from-gnu:\n\ttrue\n")
	writeFile(t, dir, "Makefile", "from-upper:\n\ttrue\n")

	tasks, warn := discoverSource(osFiles{}, makeSource(), dir)
	if warn != nil {
		t.Fatalf("discoverSource() error = %v", warn)
	}
	if len(tasks) != 1 || tasks[0].Name != "from-gnu" || tasks[0].Source != "GNUmakefile" {
		t.Errorf("discoverSource() = %+v, want the GNUmakefile task with the GNUmakefile badge", tasks)
	}
}

// TestDiscoverSourcePassesFileNameToParser: a source with several candidate
// files can list formats that need different parsers, such as the INI and TOML
// files of tox. The framework hands the parser the base name of the winning
// file, next to the directory and the bytes, so the parser can dispatch on the
// file it actually read. The fixtures write each file's name as its content,
// so the test can tell the three arguments apart.
func TestDiscoverSourcePassesFileNameToParser(t *testing.T) {
	tests := []struct {
		name     string
		existing []string
		want     string
	}{
		{
			name:     "the second of two candidates wins",
			existing: []string{"second.cfg"},
			want:     "second.cfg",
		},
		{
			name:     "the first candidate wins when both exist",
			existing: []string{"first.cfg", "second.cfg"},
			want:     "first.cfg",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			for _, name := range tt.existing {
				writeFile(t, dir, name, name)
			}

			var gotDir, gotName string
			var gotData []byte
			src := source{
				SourceInfo: SourceInfo{ID: "probe", Label: "probe", Files: []string{"first.cfg", "second.cfg"}},
				Parse: func(in parseInput) ([]Task, error) {
					gotDir, gotName, gotData = in.Dir, in.Name, in.Data
					return nil, nil
				},
			}

			if _, err := discoverSource(osFiles{}, src, dir); err != nil {
				t.Fatalf("discoverSource() error = %v", err)
			}
			if gotName != tt.want {
				t.Errorf("parser file name = %q, want %q", gotName, tt.want)
			}
			if gotDir != dir {
				t.Errorf("parser directory = %q, want %q", gotDir, dir)
			}
			if string(gotData) != tt.want {
				t.Errorf("parser data = %q, want the content of %s", gotData, tt.want)
			}
		})
	}
}

func TestDiscoverCargoMakeTasks(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, dir, "Makefile.toml", `
[tasks.format]
description = "Run rustfmt"
command = "rustfmt"

[tasks.build]
command = "cargo"
args = ["build", "--release"]

[tasks.internal]
private = true
command = "echo internal"

[tasks.disabled]
disabled = true
command = "echo disabled"
`)

	got, warn := discoverSource(osFiles{}, cargoMakeSource(), dir)
	if warn != nil {
		t.Fatalf("discoverSource() error = %v", warn)
	}
	want := []Task{
		{Source: "Makefile.toml", Name: "build", Desc: "cargo build --release", Args: []string{"cargo", "make", "build"}},
		{Source: "Makefile.toml", Name: "format", Desc: "Run rustfmt", Args: []string{"cargo", "make", "format"}},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("discoverSource() = %+v, want %+v", got, want)
	}
}

func TestDiscoverCargoMakeTasksBrokenToml(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, dir, "Makefile.toml", "[tasks\n")

	_, warn := discoverSource(osFiles{}, cargoMakeSource(), dir)
	if warn == nil || !strings.Contains(warn.Error(), "Makefile.toml") {
		t.Errorf("discoverSource() error = %v, want a Makefile.toml parse error", warn)
	}
}

// TestDiscoverCargoMakeTasksWithoutTasks pins the zero-task form of the
// cargo-make source: a Makefile.toml that declares no task yields no tasks,
// and the parsers report no tasks as nil.
func TestDiscoverCargoMakeTasksWithoutTasks(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, dir, "Makefile.toml", "[config]\ninit_task = \"build\"\n")

	tasks, warn := discoverSource(osFiles{}, cargoMakeSource(), dir)
	if warn != nil {
		t.Fatalf("discoverSource() error = %v", warn)
	}
	if tasks != nil {
		t.Errorf("discoverSource() = %+v, want nil tasks", tasks)
	}
}

func TestDiscoverTasksMergesSources(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, dir, "package.json", `{"scripts": {"build": "go build ./..."}}`)
	// GNUmakefile, not Makefile: on the case-insensitive filesystem of macOS
	// the name "Makefile" also matches the earlier "makefile" candidate, and
	// the badge would change.
	writeFile(t, dir, "GNUmakefile", "test:\n\tgo test ./...\n")
	writeFile(t, dir, "Makefile.toml", "[tasks.fmt]\ndescription = \"Format\"\n")
	writeFile(t, dir, ".cargo/config.toml", "[alias]\nlint = \"clippy\"\n")

	tasks, warns := Discover(osFiles{}, dir, Settings{})
	if len(warns) != 0 {
		t.Fatalf("Discover() warnings = %v, want none", warns)
	}

	var sources []string
	for _, task := range tasks {
		sources = append(sources, task.Source)
	}
	if want := []string{"package.json", "GNUmakefile", "Makefile.toml", ".cargo/config.toml"}; !reflect.DeepEqual(sources, want) {
		t.Errorf("task sources = %v, want %v", sources, want)
	}
}

// TestDiscoverTasksTaskfileOrder: a directory with both a package.json and a
// Taskfile lists the package scripts first and the Taskfile tasks second. The
// rc tasks stay on top.
func TestDiscoverTasksTaskfileOrder(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, dir, "package.json", `{"scripts": {"dev": "vite"}}`)
	writeFile(t, dir, "Taskfile.yml", "version: '3'\ntasks:\n  build:\n    desc: Build the app\n")

	settings := Settings{Tasks: []RCTask{{Name: "deploy", Command: "./deploy.sh"}}}
	tasks, warns := Discover(osFiles{}, dir, settings)
	if len(warns) != 0 {
		t.Fatalf("Discover() warnings = %v, want none", warns)
	}

	var got []string
	for _, task := range tasks {
		got = append(got, task.Source+"/"+task.Name)
	}
	want := []string{"rc/deploy", "package.json/dev", "Taskfile.yml/build"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("tasks = %v, want %v", got, want)
	}
}

func TestDiscoverTasksSkipsBrokenSource(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, dir, "package.json", `not json`)
	writeFile(t, dir, "Makefile", "build:\n\techo hi\n")

	tasks, warns := Discover(osFiles{}, dir, Settings{})
	if len(warns) != 1 {
		t.Fatalf("Discover() warnings = %v, want exactly one", warns)
	}
	if len(tasks) != 1 || tasks[0].Name != "build" {
		t.Errorf("Discover() tasks = %+v, want the Makefile build task", tasks)
	}
}

// TestDiscoverTasksRCTasksFirst: rc tasks come first, and they run through the
// shell. Their description defaults to the command, and a relative cwd
// resolves against the project directory.
func TestDiscoverTasksRCTasksFirst(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, dir, "package.json", `{"scripts": {"build": "go build ./..."}}`)

	settings := Settings{Tasks: []RCTask{
		{Name: "deploy", Command: "scripts/deploy.sh --prod", Description: "Deploy to production", Cwd: "ops"},
		{Name: "status", Command: "git status"},
	}}

	tasks, warns := Discover(osFiles{}, dir, settings)
	if len(warns) != 0 {
		t.Fatalf("Discover() warnings = %v, want none", warns)
	}
	want := []Task{
		{Source: "rc", Name: "deploy", Desc: "Deploy to production", Args: shellCommand("scripts/deploy.sh --prod"), Dir: filepath.Join(dir, "ops")},
		{Source: "rc", Name: "status", Desc: "git status", Args: shellCommand("git status")},
		{Source: "package.json", Name: "build", Desc: "go build ./...", Args: []string{"npm", "run", "build"}},
	}
	if !reflect.DeepEqual(tasks, want) {
		t.Errorf("Discover() = %+v, want %+v", tasks, want)
	}
}

// TestDiscoverTasksRCShadowsBuiltin: an rc task hides the built-in task with
// the same name.
func TestDiscoverTasksRCShadowsBuiltin(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, dir, "package.json", `{"scripts": {"build": "go build ./..."}}`)

	settings := Settings{Tasks: []RCTask{{Name: "build", Command: "make -C tools build"}}}
	tasks, warns := Discover(osFiles{}, dir, settings)
	if len(warns) != 0 {
		t.Fatalf("Discover() warnings = %v, want none", warns)
	}
	if len(tasks) != 1 || tasks[0].Source != "rc" || tasks[0].Name != "build" {
		t.Errorf("Discover() = %+v, want just the rc build task", tasks)
	}
}

// TestDiscoverTasksDisabledSourceIsNotRead: discovery does not read a disabled
// source at all, so a file that the source could not parse cannot warn.
func TestDiscoverTasksDisabledSourceIsNotRead(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, dir, "Makefile.toml", "[tasks\n") // The file is broken, but its source is disabled.
	writeFile(t, dir, "Makefile", "build:\n\techo hi\n")

	tasks, warns := Discover(osFiles{}, dir, Settings{Disable: []string{"cargo-make"}})
	if len(warns) != 0 {
		t.Fatalf("Discover() warnings = %v, want none from the disabled source", warns)
	}
	if len(tasks) != 1 || tasks[0].Name != "build" {
		t.Errorf("Discover() = %+v, want the Makefile build task", tasks)
	}
}

// TestDiscoverTasksUnknownDisableEntry: discovery reports a disable entry that
// names no source with the known IDs, and it disables no source. The warning
// is a registry warning keyed on the raw entry, so it matches the rc loader's
// validation of the same entry.
func TestDiscoverTasksUnknownDisableEntry(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, dir, "Makefile", "build:\n\techo hi\n")

	tasks, warns := Discover(osFiles{}, dir, Settings{Disable: []string{"cargo"}})
	want := `disable: unknown source "cargo"; known sources: ` +
		"npm, make, task, just, cargo-make, cargo-alias, devbox, composer, deno, mise, poe, pdm, taskipy, hatch, tox, pipenv"
	if len(warns) != 1 || warns[0].Error() != want {
		t.Errorf("Discover() warnings = %v, want exactly %q", warns, want)
	}
	if warns[0].Kind() != KindRegistry || warns[0].Key() != "registry:cargo" {
		t.Errorf("warning identity = %s %q, want registry:cargo", warns[0].Kind(), warns[0].Key())
	}
	if len(tasks) != 1 || tasks[0].Name != "build" {
		t.Errorf("Discover() = %+v, want the Makefile build task", tasks)
	}
}

// TestDiscoverTasksFileNameDoesNotDisable: the disable option takes IDs, so a
// file name warns with the ID to use, and the source still runs.
func TestDiscoverTasksFileNameDoesNotDisable(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, dir, "Makefile", "build:\n\techo hi\n")

	tasks, warns := Discover(osFiles{}, dir, Settings{Disable: []string{"Makefile"}})
	want := `disable: "Makefile" is a file name; use "make"`
	if len(warns) != 1 || warns[0].Error() != want {
		t.Errorf("Discover() warnings = %v, want exactly %q", warns, want)
	}
	if warns[0].Kind() != KindRegistry || warns[0].Key() != "registry:Makefile" {
		t.Errorf("warning identity = %s %q, want registry:Makefile", warns[0].Kind(), warns[0].Key())
	}
	if len(tasks) != 1 || tasks[0].Name != "build" {
		t.Errorf("Discover() = %+v, want the Makefile build task", tasks)
	}
}

// TestDiscoverWarningKeyStableFromSubdirectory: the same broken file warns
// with the same identity from the project directory and from its
// subdirectory. Only the message names the directory the picker started from,
// so a dismissal made from one directory holds from the other. The badge in
// the message changes; the key does not.
func TestDiscoverWarningKeyStableFromSubdirectory(t *testing.T) {
	root := t.TempDir()
	sub := filepath.Join(root, "sub")
	if err := os.MkdirAll(sub, 0o750); err != nil {
		t.Fatal(err)
	}
	// Broken YAML, so the Taskfile source fails to parse. The source also
	// searches the parent directories, which is what walks it into sub.
	writeFile(t, root, "Taskfile.yml", "version: ['\n")

	_, rootWarns := Discover(osFiles{}, root, Settings{})
	if len(rootWarns) != 1 {
		t.Fatalf("Discover(root) warnings = %v, want one", rootWarns)
	}
	_, subWarns := Discover(osFiles{}, sub, Settings{})
	if len(subWarns) != 1 {
		t.Fatalf("Discover(sub) warnings = %v, want one", subWarns)
	}

	if rootWarns[0].Key() != subWarns[0].Key() {
		t.Errorf("key from root = %q, key from sub = %q, want equal", rootWarns[0].Key(), subWarns[0].Key())
	}
	if !strings.Contains(rootWarns[0].Error(), "Taskfile.yml") {
		t.Errorf("message from root = %q, want it to name the file", rootWarns[0].Error())
	}
	if !strings.Contains(subWarns[0].Error(), "../Taskfile.yml") {
		t.Errorf("message from sub = %q, want the parent-walk badge", subWarns[0].Error())
	}
}

// TestDiscoverWarningReadAndParseShareKey: a read failure and a parse failure
// of one file produce the same warning. One broken file holds one identity,
// whatever the parser complains about first, so `d` means what it says even
// when an upgrade deepens the complaint.
func TestDiscoverWarningReadAndParseShareKey(t *testing.T) {
	broken := t.TempDir()
	writeFile(t, broken, "package.json", `not json`)

	// A directory named like the file makes the read fail where a parse
	// would have.
	unreadable := t.TempDir()
	if err := os.MkdirAll(filepath.Join(unreadable, "package.json"), 0o750); err != nil {
		t.Fatal(err)
	}

	_, brokenWarns := Discover(osFiles{}, broken, Settings{})
	_, unreadableWarns := Discover(osFiles{}, unreadable, Settings{})
	if len(brokenWarns) != 1 || len(unreadableWarns) != 1 {
		t.Fatalf("warnings = %v and %v, want one each", brokenWarns, unreadableWarns)
	}
	if brokenWarns[0].Key() != unreadableWarns[0].Key() {
		t.Errorf("parse key = %q, read key = %q, want equal", brokenWarns[0].Key(), unreadableWarns[0].Key())
	}
	if want := "source:npm:package.json"; brokenWarns[0].Key() != want {
		t.Errorf("key = %q, want %q", brokenWarns[0].Key(), want)
	}
	if !strings.Contains(unreadableWarns[0].Error(), "package.json") {
		t.Errorf("read message = %q, want it to name the file", unreadableWarns[0].Error())
	}
}

// TestCheckSourceID pins the registry-aware validation of source IDs. Every ID
// passes. Every file name of every source, generated from the registry,
// suggests the ID of that source. A package manager points at npm, a near miss
// in case suggests the exact ID, and an unknown name lists the known IDs. Two
// sources that share a file name list both IDs. The test builds the real
// registry from the pure constructors, so validation needs no filesystem.
func TestCheckSourceID(t *testing.T) {
	registry := defaultSources()

	t.Run("every ID is valid", func(t *testing.T) {
		for _, src := range registry {
			if err := checkSourceID(registry, src.ID); err != nil {
				t.Errorf("checkSourceID(%q) = %v, want nil", src.ID, err)
			}
		}
	})

	t.Run("every file name suggests its source", func(t *testing.T) {
		// A file name may be shared, such as the pyproject.toml of poe,
		// pdm, taskipy and hatch, so the suggestion lists every matching ID
		// in registry order.
		idsByFile := make(map[string][]string)
		for _, src := range registry {
			for _, name := range src.Files {
				idsByFile[name] = append(idsByFile[name], src.ID)
			}
		}
		for name, ids := range idsByFile {
			want := fmt.Sprintf("%q is a file name; use %q", name, ids[0])
			if len(ids) > 1 {
				quoted := make([]string, len(ids))
				for i, id := range ids {
					quoted[i] = strconv.Quote(id)
				}
				want = fmt.Sprintf("%q is a file name; use one of %s", name, strings.Join(quoted, ", "))
			}
			if err := checkSourceID(registry, name); err == nil || err.Error() != want {
				t.Errorf("checkSourceID(%q) = %v, want %q", name, err, want)
			}
		}
	})

	// Two sources may read the same file, such as a future pyproject.toml that
	// several tools read, so the suggestion lists every matching ID.
	sharedFile := []source{
		{SourceInfo: SourceInfo{ID: "pdm", Files: []string{"pyproject.toml"}}},
		{SourceInfo: SourceInfo{ID: "poe", Files: []string{"pyproject.toml"}}},
	}

	tests := []struct {
		name      string
		sources   []source // a nil value selects the real registry
		candidate string
		want      string
	}{
		{
			name:      "pnpm is a package manager",
			candidate: "pnpm",
			want:      `"pnpm" is a package manager, not a source ID; to disable package.json scripts use "npm"`,
		},
		{
			name:      "yarn is a package manager",
			candidate: "yarn",
			want:      `"yarn" is a package manager, not a source ID; to disable package.json scripts use "npm"`,
		},
		{
			name:      "bun is a package manager",
			candidate: "bun",
			want:      `"bun" is a package manager, not a source ID; to disable package.json scripts use "npm"`,
		},
		{
			name:      "case near miss suggests the ID",
			candidate: "Just",
			want:      `unknown source "Just"; did you mean "just"?`,
		},
		{
			name:      "unknown name lists the known sources",
			candidate: "cargo",
			want: "unknown source \"cargo\"; known sources: " +
				"npm, make, task, just, cargo-make, cargo-alias, devbox, composer, deno, mise, poe, pdm, taskipy, hatch, tox, pipenv",
		},
		{
			name:      "a file name shared by two sources lists both",
			sources:   sharedFile,
			candidate: "pyproject.toml",
			want:      `"pyproject.toml" is a file name; use one of "pdm", "poe"`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			sources := tt.sources
			if sources == nil {
				sources = registry
			}
			got := checkSourceID(sources, tt.candidate)
			if got == nil || got.Error() != tt.want {
				t.Errorf("checkSourceID(%q) = %v, want %q", tt.candidate, got, tt.want)
			}
		})
	}
}

// TestCheckSourceIDNeedsNoFiles: the registry builds from pure constructors,
// so CheckSourceID validates IDs without any filesystem. Every ID passes, and
// a file name suggests the ID of its source.
func TestCheckSourceIDNeedsNoFiles(t *testing.T) {
	for _, info := range Sources() {
		if err := CheckSourceID(info.ID); err != nil {
			t.Errorf("CheckSourceID(%q) = %v, want nil", info.ID, err)
		}
	}
	got := CheckSourceID("Makefile.toml")
	want := `"Makefile.toml" is a file name; use "cargo-make"`
	if got == nil || got.Error() != want {
		t.Errorf("CheckSourceID(%q) = %v, want %q", "Makefile.toml", got, want)
	}
}

// TestEmptyFile pins the seam's report of a file whose data is all
// whitespace. A byte order mark is not whitespace, so a file that holds only
// one still reaches the parser, as today.
func TestEmptyFile(t *testing.T) {
	tests := []struct {
		name string
		data []byte
		want bool
	}{
		{name: "nil data", data: nil, want: true},
		{name: "empty data", data: []byte{}, want: true},
		{name: "spaces, tabs and newlines", data: []byte(" \t\r\n \n"), want: true},
		{name: "one word", data: []byte("run"), want: false},
		{name: "comment only", data: []byte("# a comment"), want: false},
		{name: "byte order mark only", data: []byte("\xEF\xBB\xBF"), want: false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := emptyFile(tt.data); got != tt.want {
				t.Errorf("emptyFile(%q) = %v, want %v", tt.data, got, tt.want)
			}
		})
	}
}

// TestSortSourceTasks pins the listing order of the seam: the tasks of a
// source arrive sorted by name, unless the source declares KeepOrder. The
// cases set the field on synthetic sources, so no source ID enters the test.
// The registry table in sources_test.go pins that make and hatch set it.
func TestSortSourceTasks(t *testing.T) {
	tests := []struct {
		name      string
		keepOrder bool
		in        []Task
		want      []Task
	}{
		{
			name: "tasks arrive sorted by name",
			in:   []Task{{Name: "test"}, {Name: "build"}, {Name: "fmt"}},
			want: []Task{{Name: "build"}, {Name: "fmt"}, {Name: "test"}},
		},
		{
			name: "sorting keeps every task whole",
			in:   []Task{{Name: "zzz", Desc: "the z task"}, {Name: "aaa", Desc: "the a task"}},
			want: []Task{{Name: "aaa", Desc: "the a task"}, {Name: "zzz", Desc: "the z task"}},
		},
		{
			name: "no tasks stay no tasks",
			in:   nil,
			want: nil,
		},
		{
			name:      "keep order returns the parser order unchanged",
			keepOrder: true,
			in:        []Task{{Name: "build"}, {Name: "test"}, {Name: "clean"}, {Name: "run"}},
			want:      []Task{{Name: "build"}, {Name: "test"}, {Name: "clean"}, {Name: "run"}},
		},
		{
			name:      "keep order returns colon-separated names unchanged",
			keepOrder: true,
			in:        []Task{{Name: "default:z"}, {Name: "default-dev:a"}},
			want:      []Task{{Name: "default:z"}, {Name: "default-dev:a"}},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			src := source{SourceInfo: SourceInfo{KeepOrder: tt.keepOrder}}
			got := sortSourceTasks(src, tt.in)
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("sortSourceTasks(KeepOrder=%v) = %+v, want %+v", tt.keepOrder, got, tt.want)
			}
		})
	}
}

// TestDiscoverSourceEmptyFileLikeMissing pins the seam's first law through a
// source that searches parents: a file that holds only whitespace reports
// like a missing one with no tasks and no warning, and the search does not
// continue above it, because a file was read.
func TestDiscoverSourceEmptyFileLikeMissing(t *testing.T) {
	tests := []struct {
		name     string
		emptyDoc string
	}{
		{name: "empty file", emptyDoc: ""},
		{name: "whitespace-only file", emptyDoc: " \n\t\n"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			parent := t.TempDir()
			writeFile(t, parent, "pyproject.toml", "[tool.taskipy.tasks]\nup = \"task up\"\n")
			dir := filepath.Join(parent, "sub")
			writeFile(t, dir, "pyproject.toml", tt.emptyDoc)

			tasks, warn := discoverSource(osFiles{}, taskipySource(), dir)
			if warn != nil {
				t.Fatalf("discoverSource() error = %v", warn)
			}
			if tasks != nil {
				t.Errorf("discoverSource() = %+v, want nil tasks", tasks)
			}
		})
	}
}
