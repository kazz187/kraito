//go:build darwin

package main

/*
#cgo LDFLAGS: -framework Foundation -framework Cocoa -framework WebKit

#include <stdlib.h>

void StartNativeFileDrag(const char *filePath);
*/
import "C"
import "unsafe"

// StartFileDrag initiates a native macOS file drag from the WKWebView.
func (a *App) StartFileDrag(filePath string) {
	cPath := C.CString(filePath)
	defer C.free(unsafe.Pointer(cPath))
	C.StartNativeFileDrag(cPath)
}
