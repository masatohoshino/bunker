//go:build !linux && !darwin && !windows

package main

// networkFS cannot tell the filesystem here.
func networkFS(string) (string, bool) { return "", false }
