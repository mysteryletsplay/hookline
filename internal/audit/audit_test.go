package audit

import (
	"bufio"
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func readEvents(t *testing.T, path string) []Event {
	t.Helper()
	f, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	var events []Event
	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		var e Event
		if err := json.Unmarshal(scanner.Bytes(), &e); err != nil {
			t.Fatalf("line is not a JSON object: %q", scanner.Text())
		}
		events = append(events, e)
	}
	return events
}

func TestRecordWritesJSONLines(t *testing.T) {
	path := filepath.Join(t.TempDir(), "audit.log")
	if err := Setup(&Config{Enabled: true, Path: path}); err != nil {
		t.Fatal(err)
	}
	defer Close()

	Record(Event{Event: EventLoginSuccess, Outcome: OutcomeSuccess, OrganizationID: 7,
		Actor: &Actor{ID: 3, Username: "anna", Role: "admin"}, SourceIP: "203.0.113.5"})
	// A username chosen to forge a second entry.
	Record(Event{Event: EventLoginFailure, Outcome: OutcomeFailure, Reason: ReasonUnknownUser,
		Actor: &Actor{Username: "x\"}\n{\"event\":\"login_success\",\"outcome\":\"success"}})

	events := readEvents(t, path)
	if len(events) != 2 {
		t.Fatalf("expected 2 entries, got %d", len(events))
	}
	if events[0].Event != EventLoginSuccess || events[0].OrganizationID != 7 || events[0].Actor.Username != "anna" || events[0].Time.IsZero() {
		t.Fatalf("unexpected first entry: %+v", events[0])
	}
	if events[1].Event != EventLoginFailure || !strings.Contains(events[1].Actor.Username, "login_success") {
		t.Fatalf("the forged username did not stay inside its field: %+v", events[1])
	}
}

func TestLogFileIsPrivate(t *testing.T) {
	path := filepath.Join(t.TempDir(), "audit.log")
	// A file that already exists with a wider mode is tightened.
	if err := os.WriteFile(path, nil, 0644); err != nil {
		t.Fatal(err)
	}
	if err := Setup(&Config{Enabled: true, Path: path}); err != nil {
		t.Fatal(err)
	}
	defer Close()
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if mode := info.Mode().Perm(); mode != 0600 {
		t.Fatalf("audit log has mode %o, expected 600", mode)
	}
}

func TestDisabledAndInvalidConfig(t *testing.T) {
	if err := Setup(nil); err != nil || Enabled() {
		t.Fatalf("nil config must turn the log off: %v", err)
	}
	if err := Setup(&Config{Enabled: false, Path: "/nonexistent/audit.log"}); err != nil || Enabled() {
		t.Fatalf("a disabled config must not open anything: %v", err)
	}
	Record(Event{Event: EventLoginSuccess}) // must not panic
	if err := Setup(&Config{Enabled: true}); err == nil {
		t.Fatal("enabled without a path must be an error")
	}
	if err := Setup(&Config{Enabled: true, Path: filepath.Join(t.TempDir(), "missing", "audit.log")}); err == nil {
		t.Fatal("a path that cannot be opened must be an error")
	}
}

func TestSetupAppends(t *testing.T) {
	path := filepath.Join(t.TempDir(), "audit.log")
	for i := 0; i < 2; i++ {
		if err := Setup(&Config{Enabled: true, Path: path}); err != nil {
			t.Fatal(err)
		}
		Record(Event{Event: EventUserCreated, Outcome: OutcomeSuccess})
		if err := Close(); err != nil {
			t.Fatal(err)
		}
	}
	if n := len(readEvents(t, path)); n != 2 {
		t.Fatalf("a restart must append, got %d entries", n)
	}
}

func TestSetWriter(t *testing.T) {
	var buf bytes.Buffer
	restore := SetWriter(&buf)
	Record(Event{Event: EventCampaignExported, Outcome: OutcomeSuccess})
	restore()
	Record(Event{Event: EventCampaignDeleted, Outcome: OutcomeSuccess})
	if got := strings.Count(buf.String(), "\n"); got != 1 {
		t.Fatalf("expected 1 entry in the buffer, got %d", got)
	}
}
