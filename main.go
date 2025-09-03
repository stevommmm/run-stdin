package main

import (
	"flag"
	"fmt"
	"io"
	"log"
	"os"

	"golang.org/x/sys/unix"
)

func main() {
	// Parse any supplied args and use them for our stdin exec below
	flag.Parse()

	// Create in-memory file handle
	fd, err := unix.MemfdCreate("stdin", unix.FD_CLOEXEC)
	if err != nil {
		log.Fatal(err)
	}

	// Copy our stdin top our memfile until EOF
	out := os.NewFile(uintptr(fd), "")
	io.Copy(out, os.Stdin)
	// Execute memory file via fd - there is a fexecve but go doesn't expose it
	log.Fatal(unix.Exec(fmt.Sprintf("/proc/self/fd/%d", fd), flag.Args(), os.Environ()))
}
