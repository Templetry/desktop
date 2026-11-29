//go:build !windows

package main

import "errors"

func launchInstaller(string) error {
	return errors.New("in-app update is Windows-only")
}
