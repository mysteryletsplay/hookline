package safe

import (
	"sync"
	"testing"
)

func TestDoRecoversPanic(t *testing.T) {
	if !Do("test", func() { panic("boom") }) {
		t.Fatal("expected Do to report the panic")
	}
	if Do("test", func() {}) {
		t.Fatal("Do reported a panic that did not happen")
	}
}

// A panic in a background goroutine must not end the test binary, which is
// what it would do to the server.
func TestGoRecoversPanic(t *testing.T) {
	var wg sync.WaitGroup
	wg.Add(1)
	Go("test", func() {
		defer wg.Done()
		var m map[string]int
		m["x"] = 1
	})
	wg.Wait()
}
