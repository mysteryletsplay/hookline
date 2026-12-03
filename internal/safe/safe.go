// Package safe runs background work so that a panic in it is logged instead
// of ending the whole process.
//
// net/http recovers a panic in a request handler, but a panic in any other
// goroutine terminates the program: one malformed mail or mailbox message
// would take the admin server, the phishing server and every running
// campaign down with it.
package safe

import (
	"runtime/debug"

	log "github.com/hookline/hookline/internal/logger"
)

// Go starts fn in a new goroutine and recovers a panic in it. name says what
// the goroutine was doing and ends up in the log entry.
func Go(name string, fn func()) {
	go Do(name, fn)
}

// Do calls fn and recovers a panic in it. It reports whether fn panicked.
func Do(name string, fn func()) (panicked bool) {
	defer func() {
		if r := recover(); r != nil {
			panicked = true
			log.Errorf("recovered from panic in %s: %v\n%s", name, r, debug.Stack())
		}
	}()
	fn()
	return false
}
