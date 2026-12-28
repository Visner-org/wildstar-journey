package main

import (
	"os"
	"os/exec"
	"syscall"
	"unsafe"
)

var (
	kernel32      = syscall.NewLazyDLL("kernel32.dll")
	advapi32      = syscall.NewLazyDLL("advapi32.dll")
	attachConsole = kernel32.NewProc("AttachConsole")
	allocConsole  = kernel32.NewProc("AllocConsole")
	setTitle      = kernel32.NewProc("SetConsoleTitleW")
	setKeyValue   = advapi32.NewProc("RegSetKeyValueW")
	delKeyValue   = advapi32.NewProc("RegDeleteKeyValueW")
	getValue      = advapi32.NewProc("RegGetValueW")
)

// openConsole: the program is built without a window of its own, so the copy that starts with
// Windows shows nothing. The commands that ask something open one here; it says if it did.
func openConsole(cmd string) bool {
	if cmd == "run" {
		return false
	}
	if t, err := syscall.GetFileType(syscall.Handle(os.Stdout.Fd())); err == nil && (t == syscall.FILE_TYPE_DISK || t == syscall.FILE_TYPE_PIPE) {
		return false // the output already goes to a file or another program
	}
	opened := false
	if cmd == "" || cmd == "setup" || cmd == "uninstall" {
		r, _, _ := allocConsole.Call()
		opened = r != 0
	} else {
		attachConsole.Call(uintptr(^uint32(0))) // the command window it was typed in
	}
	if opened {
		title, _ := syscall.UTF16PtrFromString("Journey uploader")
		setTitle.Call(uintptr(unsafe.Pointer(title)))
	}
	if f, err := os.OpenFile("CONIN$", os.O_RDWR, 0); err == nil {
		os.Stdin = f
	}
	if f, err := os.OpenFile("CONOUT$", os.O_RDWR, 0); err == nil {
		os.Stdout, os.Stderr = f, f
	}
	return opened
}

func lockFile(path string) (func(), bool) {
	p, err := syscall.UTF16PtrFromString(path)
	if err != nil {
		return nil, false
	}
	// Shared with nobody: a second open fails until this one is closed.
	h, err := syscall.CreateFile(p, syscall.GENERIC_READ|syscall.GENERIC_WRITE, 0, nil,
		syscall.OPEN_ALWAYS, syscall.FILE_ATTRIBUTE_NORMAL, 0)
	if err != nil {
		return nil, false
	}
	return func() { syscall.CloseHandle(h) }, true
}

const (
	hkcu       = 0x80000001
	regSZ      = 1
	rrfRtRegSZ = 2
	notFound   = 2
)

func runKey() (key, name *uint16) {
	key, _ = syscall.UTF16PtrFromString(`Software\Microsoft\Windows\CurrentVersion\Run`)
	name, _ = syscall.UTF16PtrFromString("JourneyUploader")
	return key, name
}

func startupOn(_ dir, exe string) error {
	value, err := syscall.UTF16FromString(`"` + exe + `" run`)
	if err != nil {
		return err
	}
	key, name := runKey()
	if r, _, _ := setKeyValue.Call(hkcu, uintptr(unsafe.Pointer(key)), uintptr(unsafe.Pointer(name)), regSZ, uintptr(unsafe.Pointer(&value[0])), uintptr(len(value)*2)); r != 0 {
		return syscall.Errno(r)
	}
	cmd := exec.Command(exe, "run")
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: syscall.CREATE_NEW_PROCESS_GROUP}
	if err := cmd.Start(); err != nil {
		return err
	}
	return cmd.Process.Release()
}

func startupOff(dir) error {
	key, name := runKey()
	if r, _, _ := delKeyValue.Call(hkcu, uintptr(unsafe.Pointer(key)), uintptr(unsafe.Pointer(name))); r != 0 && r != notFound {
		return syscall.Errno(r)
	}
	return nil
}

func startupIsOn(dir) bool {
	key, name := runKey()
	r, _, _ := getValue.Call(hkcu, uintptr(unsafe.Pointer(key)), uintptr(unsafe.Pointer(name)), rrfRtRegSZ, 0, 0, 0)
	return r == 0
}
