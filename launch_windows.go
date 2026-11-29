//go:build windows

package main

import (
	"fmt"

	"golang.org/x/sys/windows"
)

// launchInstaller starts the downloaded installer through ShellExecute, which shows the
// UAC prompt the NSIS installer's elevation manifest needs (plain CreateProcess fails
// with "requires elevation"). Unlike `cmd /C start`, nothing here is parsed by a shell,
// so the path cannot be read as extra commands.
func launchInstaller(path string) error {
	verb, err := windows.UTF16PtrFromString("open")
	if err != nil {
		return err
	}
	file, err := windows.UTF16PtrFromString(path)
	if err != nil {
		return err
	}
	if err := windows.ShellExecute(0, verb, file, nil, nil, windows.SW_SHOWNORMAL); err != nil {
		return fmt.Errorf("ShellExecute: %w", err)
	}
	return nil
}
