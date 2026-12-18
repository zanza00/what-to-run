package core

import (
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"slices"
	"strings"
	"testing"
)

// upwardSearchDir is the in-repo fixture for the parent-directory search. The
// task files sit in its root, and a/b is the subdirectory that the tests start
// from.
const upwardSearchDir = "testdata/upward-search"

// TestDiscoverSourceSearchesParentsJust: from a subdirectory without a local
// justfile, the source finds the file of the ancestor and badges it with its
// relative path.
func TestDiscoverSourceSearchesParentsJust(t *testing.T) {
	dir := filepath.Join(upwardSearchDir, "a", "b")

	tasks, warn := discoverSource(osFiles{}, justfileSource(), dir)
	if warn != nil {
		t.Fatalf("discoverSource() error = %v", warn)
	}
	want := []Task{badgeTask("../../justfile", justTask("build", "Build the project"))}
	if !reflect.DeepEqual(tasks, want) {
		t.Errorf("discoverSource() = %+v, want %+v", tasks, want)
	}
}

// TestDiscoverSourceSearchesParentsTask: the Taskfile source searches the
// parents too, and it uses the same relative badge.
func TestDiscoverSourceSearchesParentsTask(t *testing.T) {
	dir := filepath.Join(upwardSearchDir, "a", "b")

	tasks, warn := discoverSource(osFiles{}, taskfileSource(), dir)
	if warn != nil {
		t.Fatalf("discoverSource() error = %v", warn)
	}
	want := []Task{{Source: "../../Taskfile.yml", Name: "build", Desc: "Build the project", Args: []string{"task", "build"}}}
	if !reflect.DeepEqual(tasks, want) {
		t.Errorf("discoverSource() = %+v, want %+v", tasks, want)
	}
}

// TestDiscoverSourceDoesNotSearchParentsForPackageJSON: the package.json
// source reads one directory only, so discovery ignores the file of an
// ancestor.
func TestDiscoverSourceDoesNotSearchParentsForPackageJSON(t *testing.T) {
	dir := filepath.Join(upwardSearchDir, "a", "b")

	got, warn := discoverSource(osFiles{}, packageJSONSource(), dir)
	if warn != nil || got != nil {
		t.Errorf("discoverSource() from a subdirectory = %v, %v; want nil, nil", got, warn)
	}
}

// TestRegistryInvariants pins the metadata that every built-in source carries:
// IDs, labels, display files, candidate order, parse functions, parent search
// and keep order. The test builds the registry from pure constructors, which
// proves that the metadata needs no disk. It also runs the checks against
// broken fixtures, so the failure messages are part of the test. The cases
// whose point is a position keep their indices. Their comments state what
// that position tests.
func TestRegistryInvariants(t *testing.T) {
	if errs := checkRegistry(defaultSources()); len(errs) != 0 {
		t.Fatalf("defaultSources() invariants = %v, want none", errs)
	}

	tests := []struct {
		name   string
		mutate func([]source) []source
		want   string
	}{
		{
			name:   "empty id",
			mutate: func(srcs []source) []source { sourceByID(srcs, "npm").ID = ""; return srcs },
			want:   "empty ID",
		},
		{
			name:   "wrong-case id",
			mutate: func(srcs []source) []source { sourceByID(srcs, "npm").ID = "NPM"; return srcs },
			want:   "lowercase kebab-case",
		},
		{
			name:   "malformed id",
			mutate: func(srcs []source) []source { sourceByID(srcs, "cargo-make").ID = "cargo_make"; return srcs },
			want:   "lowercase kebab-case",
		},
		{
			name: "duplicate id",
			mutate: func(srcs []source) []source {
				sourceByID(srcs, "make").ID = sourceByID(srcs, "npm").ID
				return srcs
			},
			want: "duplicate ID",
		},
		{
			name: "id equal to a file name",
			mutate: func(srcs []source) []source {
				sourceByID(srcs, "npm").ID = sourceByID(srcs, "make").Files[1]
				return srcs
			},
			want: "is a file name",
		},
		{
			// The two cargo sources trade their IDs in place, so the ID of
			// each position belongs to the other position.
			name: "id out of registry order",
			mutate: func(srcs []source) []source {
				srcs[4].ID, srcs[5].ID = "cargo-alias", "cargo-make"
				return srcs
			},
			want: `ID "cargo-alias", want "cargo-make" in registry order`,
		},
		{
			name: "extra id",
			mutate: func(srcs []source) []source {
				extra := *sourceByID(srcs, "npm")
				extra.Label, extra.ID = "extra", "extra"
				extra.Files = []string{"extra.toml"}
				return append(srcs, extra)
			},
			want: "extra ID",
		},
		{
			name:   "empty label",
			mutate: func(srcs []source) []source { sourceByID(srcs, "npm").Label = ""; return srcs },
			want:   "empty label",
		},
		{
			name: "duplicate label",
			mutate: func(srcs []source) []source {
				sourceByID(srcs, "make").Label = sourceByID(srcs, "npm").Label
				return srcs
			},
			want: "duplicate label",
		},
		{
			name: "display override outside the files",
			mutate: func(srcs []source) []source {
				sourceByID(srcs, "npm").DisplayFileOverride = "nope"
				return srcs
			},
			want: "DisplayFileOverride",
		},
		{
			name: "display override on a source that needs none",
			mutate: func(srcs []source) []source {
				npm := sourceByID(srcs, "npm")
				npm.DisplayFileOverride = npm.Files[0]
				return srcs
			},
			want: "DisplayFileOverride",
		},
		{
			name: "missing display override",
			mutate: func(srcs []source) []source {
				sourceByID(srcs, "make").DisplayFileOverride = ""
				return srcs
			},
			want: "display file",
		},
		{
			name:   "resolved display file outside the files",
			mutate: func(srcs []source) []source { sourceByID(srcs, "npm").Files = nil; return srcs },
			want:   "display file",
		},
		{
			name:   "wrong first file",
			mutate: func(srcs []source) []source { sourceByID(srcs, "task").Files[0] = "nope"; return srcs },
			want:   "first file",
		},
		{
			name:   "wrong parent search",
			mutate: func(srcs []source) []source { sourceByID(srcs, "npm").SearchParents = true; return srcs },
			want:   "SearchParents",
		},
		{
			name:   "wrong keep order",
			mutate: func(srcs []source) []source { sourceByID(srcs, "make").KeepOrder = false; return srcs },
			want:   "KeepOrder",
		},
		{
			name:   "missing parser",
			mutate: func(srcs []source) []source { sourceByID(srcs, "npm").Parse = nil; return srcs },
			want:   "nil parser",
		},
		{
			// The first two sources trade their places, so the source at
			// each of the two positions belongs to the other position.
			name: "reordered sources",
			mutate: func(srcs []source) []source {
				srcs[0], srcs[1] = srcs[1], srcs[0]
				return srcs
			},
			want: "registry order",
		},
		{
			// The slice drops the first source. Every later source then
			// sits one position up. The registry counts one source short.
			name:   "missing source",
			mutate: func(srcs []source) []source { return srcs[1:] },
			want:   "15 sources, want 16",
		},
		{
			// The append copies the first source after the last one. The
			// registry then counts one source past the expected.
			name:   "extra source",
			mutate: func(srcs []source) []source { return append(srcs, srcs[0]) },
			want:   "17 sources, want 16",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			errs := checkRegistry(tt.mutate(cloneSources(defaultSources())))
			if len(errs) == 0 {
				t.Fatal("checkRegistry() = nil, want an error")
			}
			var got strings.Builder
			for _, err := range errs {
				got.WriteString(err.Error())
				got.WriteByte('\n')
			}
			if !strings.Contains(got.String(), tt.want) {
				t.Errorf("checkRegistry() = %q, want it to mention %q", got.String(), tt.want)
			}
		})
	}
}

// TestSourcesMatchesRegistry: the read-only view carries the registry metadata
// in the display order that registryOrder pins.
func TestSourcesMatchesRegistry(t *testing.T) {
	infos := Sources()
	if len(infos) != len(registryOrder) {
		t.Fatalf("Sources() has %d entries, want %d", len(infos), len(registryOrder))
	}
	for i, info := range infos {
		want := registryOrder[i]
		if info.ID != want.id {
			t.Errorf("Sources()[%d].ID = %q, want %q", i, info.ID, want.id)
		}
		if info.Label != want.label {
			t.Errorf("Sources()[%d].Label = %q, want %q", i, info.Label, want.label)
		}
		if len(info.Files) == 0 || info.Files[0] != want.firstFile {
			t.Errorf("Sources()[%d].Files = %v, want %q first", i, info.Files, want.firstFile)
		}
		if info.DisplayFileOverride != want.displayOverride {
			t.Errorf(
				"Sources()[%d].DisplayFileOverride = %q, want %q",
				i, info.DisplayFileOverride, want.displayOverride,
			)
		}
		if display := info.DisplayFile(); display != want.displayFile {
			t.Errorf("Sources()[%d].DisplayFile() = %q, want %q", i, display, want.displayFile)
		}
		if info.SearchParents != want.searchParents {
			t.Errorf("Sources()[%d].SearchParents = %v, want %v", i, info.SearchParents, want.searchParents)
		}
		if info.KeepOrder != want.keepOrder {
			t.Errorf("Sources()[%d].KeepOrder = %v, want %v", i, info.KeepOrder, want.keepOrder)
		}
	}
}

// TestSourcesReturnsCopies: a change to the read-only view, the file lists
// included, must not affect a later call.
func TestSourcesReturnsCopies(t *testing.T) {
	first := Sources()
	if len(first) == 0 {
		t.Fatal("Sources() = empty, want the built-in registry")
	}
	want := make([]SourceInfo, len(first))
	for i, info := range first {
		info.Files = slices.Clone(info.Files)
		want[i] = info
	}

	for i := range first {
		first[i].ID = "mutated"
		first[i].Label = "mutated"
		first[i].DisplayFileOverride = "mutated"
		first[i].SearchParents = !first[i].SearchParents
		first[i].KeepOrder = !first[i].KeepOrder
		for j := range first[i].Files {
			first[i].Files[j] = "mutated"
		}
		first[i].Files = append(first[i].Files, "mutated")
	}

	if got := Sources(); !reflect.DeepEqual(got, want) {
		t.Errorf("Sources() shares state with a previous call: got %+v, want %+v", got, want)
	}
}

// registryOrder is the display order of the built-in sources. Each entry has
// the stable ID, the label, the first candidate file that the source must
// prefer, the display override that it must declare, the file that the empty
// screen must show, whether it searches the parent directories, and whether it
// keeps the order of its parser. The ID names the tool, not the file:
// package.json scripts are "npm", whatever package manager runs them. The
// table pins the order itself, so checkRegistry fails on a source that is
// reordered, missing or extra.
var registryOrder = []struct {
	id              string
	label           string
	firstFile       string
	displayOverride string
	displayFile     string
	searchParents   bool
	keepOrder       bool
}{
	{id: "npm", label: "package.json", firstFile: "package.json", displayFile: "package.json"},
	{
		id:              "make",
		label:           "Makefile",
		firstFile:       "GNUmakefile",
		displayOverride: "Makefile",
		displayFile:     "Makefile",
		keepOrder:       true,
	},
	{
		id:            "task",
		label:         "Taskfile.yml",
		firstFile:     "Taskfile.yml",
		displayFile:   "Taskfile.yml",
		searchParents: true,
	},
	{
		id:            "just",
		label:         "justfile",
		firstFile:     "justfile",
		displayFile:   "justfile",
		searchParents: true,
	},
	{id: "cargo-make", label: "Makefile.toml", firstFile: "Makefile.toml", displayFile: "Makefile.toml"},
	{
		id:              "cargo-alias",
		label:           "Cargo aliases",
		firstFile:       ".cargo/config",
		displayOverride: ".cargo/config.toml",
		displayFile:     ".cargo/config.toml",
	},
	{id: "devbox", label: "devbox.json", firstFile: "devbox.json", displayFile: "devbox.json"},
	{id: "composer", label: "composer.json", firstFile: "composer.json", displayFile: "composer.json"},
	{id: "deno", label: "deno.json", firstFile: "deno.json", displayFile: "deno.json"},
	{id: "mise", label: "mise.toml", firstFile: "mise.toml", displayFile: "mise.toml"},
	{
		id:            "poe",
		label:         "Poe tasks",
		firstFile:     "pyproject.toml",
		displayFile:   "pyproject.toml",
		searchParents: true,
	},
	{
		id:            "pdm",
		label:         "PDM scripts",
		firstFile:     "pyproject.toml",
		displayFile:   "pyproject.toml",
		searchParents: true,
	},
	{
		id:            "taskipy",
		label:         "taskipy tasks",
		firstFile:     "pyproject.toml",
		displayFile:   "pyproject.toml",
		searchParents: true,
	},
	{
		id:            "hatch",
		label:         "Hatch scripts",
		firstFile:     "pyproject.toml",
		displayFile:   "pyproject.toml",
		searchParents: true,
		keepOrder:     true,
	},
	{
		id:            "tox",
		label:         "tox environments",
		firstFile:     "tox.ini",
		displayFile:   "tox.ini",
		searchParents: true,
	},
	{
		id:            "pipenv",
		label:         "Pipenv scripts",
		firstFile:     "Pipfile",
		displayFile:   "Pipfile",
		searchParents: true,
	},
}

// sourceIDPattern is the shape of a source ID: lowercase kebab-case. Such an
// ID is also a valid bare TOML key, so [sources.cargo-make] needs no quotes.
var sourceIDPattern = regexp.MustCompile(`^[a-z][a-z0-9]*(-[a-z0-9]+)*$`)

// checkSourceIDs reports the ID invariants that a built-in registry must
// satisfy. Every source declares an ID in registry order, each ID is lowercase
// kebab-case, the IDs are unique, and no ID is one of the file names that a
// source reads.
func checkSourceIDs(srcs []source) []error {
	var errs []error

	files := make(map[string]bool, len(srcs)*2)
	for _, src := range srcs {
		for _, name := range src.Files {
			files[name] = true
		}
	}

	seen := make(map[string]bool, len(srcs))
	for i, src := range srcs {
		switch {
		case src.ID == "":
			errs = append(errs, fmt.Errorf("source %q: empty ID", src.Label))
			continue
		case !sourceIDPattern.MatchString(src.ID):
			errs = append(errs, fmt.Errorf(
				"source %q: ID %q is not lowercase kebab-case",
				src.Label, src.ID,
			))
			continue
		}
		if seen[src.ID] {
			errs = append(errs, fmt.Errorf("source %q: duplicate ID %q", src.Label, src.ID))
		}
		seen[src.ID] = true

		switch {
		case i >= len(registryOrder):
			errs = append(errs, fmt.Errorf(
				"source %q: extra ID %q after the %d expected",
				src.Label, src.ID, len(registryOrder),
			))
		case src.ID != registryOrder[i].id:
			errs = append(errs, fmt.Errorf(
				"source %q: ID %q, want %q in registry order",
				src.Label, src.ID, registryOrder[i].id,
			))
		}
		if files[src.ID] {
			errs = append(errs, fmt.Errorf("source %q: ID %q is a file name", src.Label, src.ID))
		}
	}
	return errs
}

// checkRegistry reports the invariants that a built-in registry must satisfy.
// The IDs, order, labels, first files, display files, parent search and keep
// order match registryOrder, the labels are unique, and every source has a
// parser. Two sources may read the same file, so the file names are not
// unique.
func checkRegistry(srcs []source) []error {
	errs := checkSourceIDs(srcs)
	if len(srcs) != len(registryOrder) {
		errs = append(errs, fmt.Errorf("registry has %d sources, want %d", len(srcs), len(registryOrder)))
	}

	labels := make(map[string]bool, len(srcs))
	for i, src := range srcs {
		if src.Label == "" {
			errs = append(errs, fmt.Errorf("source %d: empty label", i))
			continue
		}
		if labels[src.Label] {
			errs = append(errs, fmt.Errorf("source %q: duplicate label", src.Label))
		}
		labels[src.Label] = true

		switch {
		case i >= len(registryOrder):
			errs = append(errs, fmt.Errorf("source %q: extra source after the %d expected", src.Label, len(registryOrder)))
		case src.Label != registryOrder[i].label:
			errs = append(errs, fmt.Errorf(
				"source %d: label %q, want %q in registry order",
				i, src.Label, registryOrder[i].label,
			))
		default:
			want := registryOrder[i]
			if len(src.Files) == 0 {
				errs = append(errs, fmt.Errorf("source %q: no candidate files", src.Label))
			} else if src.Files[0] != want.firstFile {
				errs = append(errs, fmt.Errorf("source %q: first file %q, want %q", src.Label, src.Files[0], want.firstFile))
			}
			if src.DisplayFileOverride != want.displayOverride {
				errs = append(errs, fmt.Errorf(
					"source %q: DisplayFileOverride = %q, want %q",
					src.Label, src.DisplayFileOverride, want.displayOverride,
				))
			}
			if display := src.DisplayFile(); display != want.displayFile {
				errs = append(errs, fmt.Errorf(
					"source %q: display file = %q, want %q",
					src.Label, display, want.displayFile,
				))
			}
			if src.SearchParents != want.searchParents {
				errs = append(errs, fmt.Errorf(
					"source %q: SearchParents = %v, want %v",
					src.Label, src.SearchParents, want.searchParents,
				))
			}
			if src.KeepOrder != want.keepOrder {
				errs = append(errs, fmt.Errorf(
					"source %q: KeepOrder = %v, want %v",
					src.Label, src.KeepOrder, want.keepOrder,
				))
			}
		}

		if src.DisplayFileOverride != "" && !slices.Contains(src.Files, src.DisplayFileOverride) {
			errs = append(errs, fmt.Errorf(
				"source %q: DisplayFileOverride %q is not a candidate",
				src.Label, src.DisplayFileOverride,
			))
		}
		if display := src.DisplayFile(); display == "" || !slices.Contains(src.Files, display) {
			errs = append(errs, fmt.Errorf("source %q: display file %q is not a candidate", src.Label, display))
		}

		if src.Parse == nil {
			errs = append(errs, fmt.Errorf("source %q: nil parser", src.Label))
		}
	}
	return errs
}

// cloneSources deep-copies the registry, so a broken fixture cannot mutate the
// slices that the real sources share.
func cloneSources(srcs []source) []source {
	out := make([]source, len(srcs))
	for i, src := range srcs {
		out[i] = src
		out[i].Files = slices.Clone(src.Files)
	}
	return out
}

// sourceByID returns the source with the given ID. The invariants test
// names the source that each mutation breaks, so a reorder of the registry
// cannot move a mutation under a different case. A missing ID is a bug in
// the table, not a registry defect, so the lookup panics.
func sourceByID(srcs []source, id string) *source {
	i := slices.IndexFunc(srcs, func(src source) bool { return src.ID == id })
	if i < 0 {
		panic(fmt.Sprintf("sourceByID: no source with ID %q", id))
	}
	return &srcs[i]
}

// TestDiscoverSourceNearestDirectoryWins: the file in the nearest ancestor
// wins over the file further up. A file in the directory itself keeps the bare
// name as its badge.
func TestDiscoverSourceNearestDirectoryWins(t *testing.T) {
	root := t.TempDir()
	child := filepath.Join(root, "child")
	grandchild := filepath.Join(child, "grandchild")
	writeFile(t, root, "justfile", "root-only:\n    echo root\n")
	writeFile(t, child, "justfile", "child-only:\n    echo child\n")
	if err := os.MkdirAll(grandchild, 0o750); err != nil {
		t.Fatal(err)
	}

	tasks, warn := discoverSource(osFiles{}, justfileSource(), grandchild)
	if warn != nil {
		t.Fatalf("discoverSource() error = %v", warn)
	}
	want := []Task{badgeTask("../justfile", justTask("child-only", ""))}
	if !reflect.DeepEqual(tasks, want) {
		t.Errorf("discoverSource() from the grandchild = %+v, want %+v", tasks, want)
	}

	tasks, warn = discoverSource(osFiles{}, justfileSource(), child)
	if warn != nil {
		t.Fatalf("discoverSource() error = %v", warn)
	}
	want = []Task{badgeTask("justfile", justTask("child-only", ""))}
	if !reflect.DeepEqual(tasks, want) {
		t.Errorf("discoverSource() from the child = %+v, want %+v", tasks, want)
	}
}

// TestDiscoverSourceSearchesParentsFromDot: the picker starts from ".", and
// filepath.Dir(".") stays ".", so the walk must normalize the directory first.
func TestDiscoverSourceSearchesParentsFromDot(t *testing.T) {
	t.Chdir(filepath.Join(upwardSearchDir, "a", "b"))

	tasks, warn := discoverSource(osFiles{}, justfileSource(), ".")
	if warn != nil {
		t.Fatalf("discoverSource() error = %v", warn)
	}
	want := []Task{badgeTask("../../justfile", justTask("build", "Build the project"))}
	if !reflect.DeepEqual(tasks, want) {
		t.Errorf("discoverSource() = %+v, want %+v", tasks, want)
	}
}
