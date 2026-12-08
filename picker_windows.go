//go:build windows

package main

import (
	"errors"
	"fmt"
	"runtime"
	"sync"
	"sync/atomic"
	"syscall"
	"unsafe"
)

var edgePID atomic.Uint32
var pickerMu sync.Mutex
var user32 = syscall.NewLazyDLL("user32.dll")
var ole32 = syscall.NewLazyDLL("ole32.dll")

// COM apartments and their dialog must stay on one OS thread.
func pick(kind string) (string, error) {
	if kind != "file" && kind != "folder" {
		return "", errors.New("Choose a file or folder.")
	}
	if !pickerMu.TryLock() {
		return "", errors.New("A selection window is already open.")
	}
	defer pickerMu.Unlock()
	owner := folioWindow()
	if owner == 0 {
		return "", errors.New("Return to the Folio window and try opening again.")
	}
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	hr, _, _ := ole32.NewProc("CoInitializeEx").Call(0, 2)
	if err := comError(hr); err != nil {
		return "", err
	}
	defer ole32.NewProc("CoUninitialize").Call()
	clsid := syscall.GUID{Data1: 0xDC1C5A9C, Data2: 0xE88A, Data3: 0x4DDE, Data4: [8]byte{0xA5, 0xA1, 0x60, 0xF8, 0x2A, 0x20, 0xAE, 0xF7}}
	iid := syscall.GUID{Data1: 0xD57C7288, Data2: 0xD4AD, Data3: 0x4768, Data4: [8]byte{0xBE, 0x02, 0x9D, 0x96, 0x95, 0x32, 0xD9, 0x60}}
	var dialog *shellObject
	hr, _, _ = ole32.NewProc("CoCreateInstance").Call(uintptr(unsafe.Pointer(&clsid)), 0, 1, uintptr(unsafe.Pointer(&iid)), uintptr(unsafe.Pointer(&dialog)))
	if err := comError(hr); err != nil {
		return "", err
	}
	defer dialog.call(2)
	// IFileDialog vtable slots follow IUnknown + IModalWindow in shobjidl_core.h.
	var options uint32
	if err := comError(dialog.call(10, uintptr(unsafe.Pointer(&options)))); err != nil {
		return "", err
	}
	options |= 0x40 | 0x800 | 0x10000000 // filesystem, existing path, don't add to Windows recent documents
	title := "Open Markdown in Folio"
	if kind == "folder" {
		options |= 0x20
		title = "Open folder in Folio"
	} else {
		options |= 0x1000 // existing file
		name, _ := syscall.UTF16PtrFromString("Markdown documents")
		spec, _ := syscall.UTF16PtrFromString("*.md;*.markdown;*.mdown;*.mkd;*.mdx")
		filter := struct{ Name, Spec *uint16 }{name, spec}
		if err := comError(dialog.call(4, 1, uintptr(unsafe.Pointer(&filter)))); err != nil {
			return "", err
		}
	}
	if err := comError(dialog.call(9, uintptr(options))); err != nil {
		return "", err
	}
	label, _ := syscall.UTF16PtrFromString(title)
	if err := comError(dialog.call(17, uintptr(unsafe.Pointer(label)))); err != nil {
		return "", err
	}
	user32.NewProc("SetForegroundWindow").Call(owner)
	hr = dialog.call(3, owner)
	if uint32(hr) == 0x800704C7 {
		return "", nil
	} // Cancel is not an error.
	if err := comError(hr); err != nil {
		return "", err
	}
	var item *shellObject
	if err := comError(dialog.call(20, uintptr(unsafe.Pointer(&item)))); err != nil {
		return "", err
	}
	defer item.call(2)
	var path *uint16
	if err := comError(item.call(5, 0x80058000, uintptr(unsafe.Pointer(&path)))); err != nil {
		return "", err
	}
	defer ole32.NewProc("CoTaskMemFree").Call(uintptr(unsafe.Pointer(path)))
	return syscall.UTF16ToString(unsafe.Slice(path, utf16Length(path))), nil
}

type shellObject struct{ vtable *[29]uintptr }

//go:uintptrescapes
func (o *shellObject) call(slot int, args ...uintptr) uintptr {
	all := append([]uintptr{uintptr(unsafe.Pointer(o))}, args...)
	hr, _, _ := syscall.SyscallN(o.vtable[slot], all...)
	runtime.KeepAlive(o)
	return hr
}
func comError(hr uintptr) error {
	if int32(hr) < 0 {
		return fmt.Errorf("Windows could not open the selection window (0x%08X). Please try again.", uint32(hr))
	}
	return nil
}
func utf16Length(p *uint16) int {
	for n := 0; n < 32768; n++ {
		if *(*uint16)(unsafe.Add(unsafe.Pointer(p), n*2)) == 0 {
			return n
		}
	}
	return 0
}

var pickerOwner atomic.Uintptr
var findFolioWindow = syscall.NewCallback(func(hwnd, _ uintptr) uintptr {
	var pid uint32
	user32.NewProc("GetWindowThreadProcessId").Call(hwnd, uintptr(unsafe.Pointer(&pid)))
	visible, _, _ := user32.NewProc("IsWindowVisible").Call(hwnd)
	var class [64]uint16
	user32.NewProc("GetClassNameW").Call(hwnd, uintptr(unsafe.Pointer(&class[0])), uintptr(len(class)))
	if pid == edgePID.Load() && pid != 0 && visible != 0 && syscall.UTF16ToString(class[:]) == "Chrome_WidgetWin_1" {
		pickerOwner.Store(hwnd)
		return 0
	}
	return 1
})

func folioWindow() uintptr {
	pickerOwner.Store(0)
	user32.NewProc("EnumWindows").Call(findFolioWindow, 0)
	return pickerOwner.Load()
}
