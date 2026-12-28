// fatmac joins an Intel and an Apple Silicon program into one macOS file (what Apple's lipo does).
// go run ./tools/fatmac out amd64 arm64
package main

import (
	"bytes"
	"encoding/binary"
	"log"
	"os"
)

const align = 14 // 16 KB pages

func main() {
	if len(os.Args) != 4 {
		log.Fatal("usage: fatmac out amd64 arm64")
	}
	var head, body bytes.Buffer
	put := func(v ...uint32) { binary.Write(&head, binary.BigEndian, v) }
	put(0xcafebabe, 2)
	const start = 1 << align
	for i, want := range []uint32{0x01000007, 0x0100000c} { // x86_64, arm64
		b, err := os.ReadFile(os.Args[2+i])
		if err != nil {
			log.Fatal(err)
		}
		le := binary.LittleEndian
		if len(b) < 32 || le.Uint32(b) != 0xfeedfacf || le.Uint32(b[4:]) != want {
			log.Fatalf("%s isn't the right kind of program", os.Args[2+i])
		}
		for body.Len()%start != 0 {
			body.WriteByte(0)
		}
		put(want, le.Uint32(b[8:]), uint32(start+body.Len()), uint32(len(b)), align)
		body.Write(b)
	}
	head.Write(make([]byte, start-head.Len()))
	if err := os.WriteFile(os.Args[1], append(head.Bytes(), body.Bytes()...), 0o755); err != nil {
		log.Fatal(err)
	}
}
