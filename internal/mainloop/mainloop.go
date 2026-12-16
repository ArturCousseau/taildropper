// Package mainloop runs a windowless command. On macOS the main thread must
// serve AppKit for the clipboard and notifications to work, so the command
// runs on another goroutine.
package mainloop

import (
	"log"
	"os"
)

// Run runs f and exits when it returns. It must be called from the main
// goroutine, locked to the main thread.
func Run(f func() error) {
	run(func() {
		if err := f(); err != nil {
			log.Fatal(err)
		}
		os.Exit(0)
	})
}
