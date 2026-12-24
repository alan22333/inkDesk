//go:build windows

package platform

import (
	"errors"
	"fmt"
	"syscall"
	"unsafe"
)

// SHFILEOPSTRUCTW layout from shellapi.h (same alignment as the C struct on
// 386/amd64/arm64 because every field has pointer or 4-byte alignment).
type shFileOpStructW struct {
	hwnd                  uintptr
	wFunc                 uint32
	pFrom                 *uint16
	pTo                   *uint16
	fFlags                uint16
	fAnyOperationsAborted int32
	hNameMappings         uintptr
	lpszProgressTitle     *uint16
}

var (
	shell32              = syscall.NewLazyDLL("shell32.dll")
	procSHFileOperationW = shell32.NewProc("SHFileOperationW")
	foDelete             = 0x0003
	fofSilent            = 0x0004
	fofNoConfirmation    = 0x0010
	fofAllowUndo         = 0x0040
	fofNoErrorUI         = 0x0400
)

// Trash sends abs to the Windows Recycle Bin. Windows does not expose the
// new path of a recycled file, so it returns "" and the service keeps its
// own copy for the undo button.
func Trash(abs, name string) (string, error) {
	if trashDisabled() {
		return "", ErrNoTrash
	}
	if _, err := syscall.UTF16FromString(abs); err != nil {
		return "", err
	}
	u16, err := syscall.UTF16FromString(abs)
	if err != nil {
		return "", err
	}
	// pFrom must end with two NUL characters.
	u16 = append(u16, 0)
	op := shFileOpStructW{
		wFunc:  uint32(foDelete),
		pFrom:  &u16[0],
		fFlags: uint16(fofAllowUndo | fofNoConfirmation | fofNoErrorUI | fofSilent),
	}
	r1, _, _ := procSHFileOperationW.Call(uintptr(unsafe.Pointer(&op)))
	if r1 != 0 {
		return "", fmt.Errorf("SHFileOperationW failed with code %d", r1)
	}
	if op.fAnyOperationsAborted != 0 {
		return "", errors.New("moving to the Recycle Bin was cancelled")
	}
	return "", nil
}

// TrashDirs is empty on Windows: the Recycle Bin has no stable file path, so
// undo relies on InkDesk's backup trash copy instead.
func TrashDirs() []string { return nil }

// AfterRestore is a no-op on Windows.
func AfterRestore(string) {}
