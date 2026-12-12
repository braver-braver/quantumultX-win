//go:build !windows

package main

// Only the Windows launcher guarantees cleanup on forced termination.
func protectSession() error { return nil }
