// Copyright (c) 2026, go-filesystems
// SPDX-License-Identifier: BSD-3-Clause

package unarchive

import (
	"errors"
	"fmt"
	"testing"

	filesystem "github.com/go-filesystems/interface"
)

// endlessFS lists one directory named "d" under every directory, forever: an
// archive whose tree has no bottom. Before List took the limits Extract has, a
// listing of it recursed until the Go stack ran out, which is a fatal error.
type endlessFS struct {
	fakeFS
	wide  int // entries per directory; 0 means one subdirectory
	calls int
}

func (e *endlessFS) ListDir(string) ([]filesystem.DirEntry, error) {
	// A walk that has no ceiling would never return; this one gives up, loudly
	// and with another error, so a missing ceiling fails the test instead of
	// hanging it.
	if e.calls++; e.calls > 5000 {
		return nil, errors.New("bottomless: the walk had no depth ceiling")
	}
	if e.wide > 0 {
		out := make([]filesystem.DirEntry, e.wide)
		for i := range out {
			out[i] = filesystem.NewDirEntry(0, fmt.Sprintf("f%d", i), 0)
		}
		return out, nil
	}
	return []filesystem.DirEntry{filesystem.NewDirEntry(0, "d", fileTypeDir)}, nil
}

func (e *endlessFS) Stat(string) (filesystem.Stat, error) {
	return filesystem.NewStat(0o100644, 0, 0), nil
}

// UA-1: List refuses a tree with no bottom instead of overflowing the stack.
func TestListRefusesEndlessDepth(t *testing.T) {
	_, err := List(&endlessFS{})
	if !errors.Is(err, ErrTooLarge) {
		t.Fatalf("List of an endless tree: %v, want ErrTooLarge", err)
	}
}

// UA-1: List stops at the entry ceiling, exactly as Extract does.
func TestListRefusesTooManyEntries(t *testing.T) {
	fsys := &endlessFS{wide: 100}
	if _, err := ListLimits(fsys, Options{MaxEntries: 100}); err != nil {
		t.Errorf("exactly the ceiling: %v", err)
	}
	if _, err := ListLimits(fsys, Options{MaxEntries: 99}); !errors.Is(err, ErrTooLarge) {
		t.Errorf("one over: %v, want ErrTooLarge", err)
	}
}

func TestListCeilingsAreExact(t *testing.T) {
	// Same tree, same numbers as the Extract tests above.
	if got, err := ListLimits(extractTree(), Options{MaxEntries: 6, MaxDepth: 3}); err != nil || len(got) != 6 {
		t.Errorf("exactly the ceilings: %d entries, %v", len(got), err)
	}
	if _, err := ListLimits(extractTree(), Options{MaxEntries: 5}); !errors.Is(err, ErrTooLarge) {
		t.Errorf("one entry over: %v", err)
	}
	if _, err := ListLimits(extractTree(), Options{MaxDepth: 2}); !errors.Is(err, ErrTooLarge) {
		t.Errorf("one level over: %v", err)
	}
	if got, err := ListLimits(extractTree(), Options{MaxEntries: -1, MaxDepth: -1}); err != nil || len(got) != 6 {
		t.Errorf("negative removes the limits: %d, %v", len(got), err)
	}
}

// UA-2: names Windows cannot store as written are refused on a Windows target.
func TestWindowsHostileNames(t *testing.T) {
	for _, name := range []string{
		"CON", "con", "NUL.txt", "aux.tar.gz", "COM1", "lpt9.log", "PRN ", "CONIN$",
		"a.txt:stream", "x:", "trailing.", "trailing ", "q?", "a<b", "p|q", "s*", "ctl\x01",
	} {
		if !windowsHostile(name) {
			t.Errorf("%q: not refused", name)
		}
	}
	for _, name := range []string{"a.txt", "console", "COM0", "COM10", "lpt", "nul2", ".hidden", "a b", "README"} {
		if windowsHostile(name) {
			t.Errorf("%q: refused", name)
		}
	}
}

func withWindowsNames(t *testing.T) {
	t.Helper()
	old := refuseWindowsNames
	refuseWindowsNames = true
	t.Cleanup(func() { refuseWindowsNames = old })
}

func TestExtractAndListRefuseWindowsNames(t *testing.T) {
	withWindowsNames(t)
	for _, name := range []string{"CON", "a.txt:stream", "dir/NUL.txt", "ok/trailing."} {
		fsys := &fakeFS{files: map[string]string{name: "x"}}
		dest := t.TempDir()
		if _, err := Extract(fsys, dest, Options{}); !errors.Is(err, ErrEscapes) {
			t.Errorf("Extract %q: %v, want ErrEscapes", name, err)
		}
		if _, err := List(fsys); !errors.Is(err, ErrEscapes) {
			t.Errorf("List %q: %v, want ErrEscapes", name, err)
		}
	}
	// On a target that is not Windows the same names are ordinary.
	refuseWindowsNames = false
	if _, err := List(&fakeFS{files: map[string]string{"a.txt:stream": "x"}}); err != nil {
		t.Errorf("a ':' on a non-Windows target: %v", err)
	}
}
