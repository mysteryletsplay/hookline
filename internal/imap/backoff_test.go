package imap

import (
	"testing"
	"time"
)

func TestBackoffDuration(t *testing.T) {
	for failures, want := range map[uint32]time.Duration{
		0:    0,
		1:    time.Second,
		2:    2 * time.Second,
		5:    16 * time.Second,
		11:   1024 * time.Second,
		12:   backoffMax,
		4000: backoffMax,
	} {
		if got := backoffDuration(failures); got != want {
			t.Errorf("after %d failures: expected %s, got %s", failures, want, got)
		}
	}
}

func TestXOAUTH2InitialResponse(t *testing.T) {
	mech, ir, err := (&xoauth2Client{username: "reports@example.com", token: "tok"}).Start()
	if err != nil || mech != "XOAUTH2" {
		t.Fatalf("unexpected mechanism %q (%v)", mech, err)
	}
	if want := "user=reports@example.com\x01auth=Bearer tok\x01\x01"; string(ir) != want {
		t.Fatalf("unexpected initial response %q", ir)
	}
}
