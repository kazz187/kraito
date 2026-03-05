//go:build !darwin

package main

// StartFileDrag is a no-op on non-macOS platforms.
func (a *App) StartFileDrag(filePath string) {}
