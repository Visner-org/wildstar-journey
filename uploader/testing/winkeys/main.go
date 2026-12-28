//go:build windows

// winkeys starts a program as a double-click would (no input or output), types into the window it opens
// and prints what that window shows. For testing/e2e.py. winkeys <program> <answer>...
package main

import (
	"fmt"
	"os"
	"strings"
	"syscall"
	"time"
	"unsafe"
)

var k = syscall.NewLazyDLL("kernel32.dll")

type key struct {
	Type, _      uint16
	Down         int32
	Repeat       uint16
	Code, Scan   uint16
	Char         uint16
	ControlState uint32
}

func main() {
	var si syscall.StartupInfo
	var pi syscall.ProcessInformation
	si.Cb = uint32(unsafe.Sizeof(si))
	si.Flags = syscall.STARTF_USESTDHANDLES // and the handles stay empty, as from Explorer
	line, _ := syscall.UTF16PtrFromString(`"` + os.Args[1] + `"`)
	if err := syscall.CreateProcess(nil, line, nil, nil, false, 8 /* DETACHED_PROCESS */, nil, nil, &si, &pi); err != nil {
		fmt.Println("couldn't start:", err)
		os.Exit(1)
	}
	out := os.NewFile(os.Stdout.Fd(), "out")
	time.Sleep(3 * time.Second)
	k.NewProc("FreeConsole").Call()
	if r, _, err := k.NewProc("AttachConsole").Call(uintptr(pi.ProcessId)); r == 0 {
		fmt.Fprintln(out, "no window:", err)
		os.Exit(1)
	}
	open := func(name string) syscall.Handle {
		p, _ := syscall.UTF16PtrFromString(name)
		h, err := syscall.CreateFile(p, syscall.GENERIC_READ|syscall.GENERIC_WRITE, 3, nil, syscall.OPEN_EXISTING, 0, 0)
		if err != nil {
			fmt.Fprintln(out, name, err)
			os.Exit(1)
		}
		return h
	}
	in, screen := open("CONIN$"), open("CONOUT$")
	show := func() {
		var text []string
		for y := 0; y < 120; y++ {
			buf := make([]uint16, 80)
			var n uint32
			k.NewProc("ReadConsoleOutputCharacterW").Call(uintptr(screen), uintptr(unsafe.Pointer(&buf[0])), 80,
				uintptr(y<<16), uintptr(unsafe.Pointer(&n)))
			text = append(text, strings.TrimRight(syscall.UTF16ToString(buf[:n]), " "))
		}
		fmt.Fprintln(out, strings.TrimRight(strings.Join(text, "\n"), "\n"))
	}
	for i, a := range os.Args[2:] {
		if i == len(os.Args)-3 {
			show() // before the last answer, which closes it
		}
		for _, c := range syscall.StringToUTF16(a + "\r") {
			if c == 0 {
				continue
			}
			for _, down := range []int32{1, 0} {
				e := key{Type: 1, Down: down, Repeat: 1, Char: c}
				if c == '\r' {
					e.Code = 13
				}
				var n uint32
				k.NewProc("WriteConsoleInputW").Call(uintptr(in), uintptr(unsafe.Pointer(&e)), 1, uintptr(unsafe.Pointer(&n)))
			}
		}
		time.Sleep(2500 * time.Millisecond)
	}
	r, _ := syscall.WaitForSingleObject(pi.Process, 10000)
	fmt.Fprintln(out, "ended:", r == 0)
}
