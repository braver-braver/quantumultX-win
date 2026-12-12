//go:build !windows

package main

import "errors"

// Only the Windows launcher guarantees cleanup on forced termination.
func protectSession() error { return nil }

func platformCommand([]string) error {
	return errors.New("background control requires Windows")
}
