// Copyright (c) 2026, go-filesystems
// SPDX-License-Identifier: BSD-3-Clause

package unarchive

import (
	"fmt"
	"runtime"
	"strings"
)

// refuseWindowsNames says whether entry names that Windows cannot hold as
// written are refused. It is true on Windows only; a variable rather than a
// constant so a test can switch it on elsewhere.
var refuseWindowsNames = runtime.GOOS == "windows"

// checkName refuses a name that is not one path component, and on Windows one
// that names a device or an alternate data stream.
func checkName(name, dir string) error {
	if name == "" || name == "." || name == ".." || strings.ContainsAny(name, `/\`) {
		return fmt.Errorf("%q in %q: %w", name, displayDir(dir), ErrEscapes)
	}
	if refuseWindowsNames && windowsHostile(name) {
		return fmt.Errorf("%q in %q is not a name Windows can write as given: %w", name, displayDir(dir), ErrEscapes)
	}
	return nil
}

// windowsHostile reports a name Windows would not store as written: a reserved
// device name (CON, PRN, AUX, NUL, COM1-9, LPT1-9 with or without an extension),
// a ':' (an alternate data stream, or a drive), a character Win32 forbids, a
// control character, or a trailing dot or space (silently stripped).
func windowsHostile(name string) bool {
	if strings.ContainsAny(name, `:<>"|?*`) {
		return true
	}
	for _, r := range name {
		if r < 0x20 {
			return true
		}
	}
	if last := name[len(name)-1]; last == '.' || last == ' ' {
		return true
	}
	stem := name
	if i := strings.IndexByte(stem, '.'); i >= 0 {
		stem = stem[:i]
	}
	stem = strings.ToUpper(strings.TrimRight(stem, " "))
	switch stem {
	case "CON", "PRN", "AUX", "NUL", "CONIN$", "CONOUT$":
		return true
	}
	if len(stem) == 4 && (strings.HasPrefix(stem, "COM") || strings.HasPrefix(stem, "LPT")) &&
		stem[3] >= '1' && stem[3] <= '9' {
		return true
	}
	return false
}
