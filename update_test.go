package main

import (
	"errors"
	"testing"
	"time"
)

func TestNewerRelease(t *testing.T) {
	cases := []struct {
		latest, current string
		want            bool
	}{
		{"v0.2.0", "v0.1.10", true},
		{"v0.1.10", "v0.1.9", true}, // numeric, not string, compare
		{"v1.0.0", "v0.9.9", true},
		{"v0.1.10", "v0.1.10", false},
		{"v0.1.9", "v0.1.10", false},
		{"", "v0.1.10", false},
		{"v0.2.0", "dev", false},
		{"v0.2.0", "v0.1.10-3-gabc123", false}, // git describe counts as dev
		{"v0.2.0", "v0.1.10-dirty", false},
		{"v0.2.0-rc1", "v0.1.10", false},
	}
	for _, c := range cases {
		if got := newerRelease(c.latest, c.current); got != c.want {
			t.Errorf("newerRelease(%q, %q) = %v, want %v", c.latest, c.current, got, c.want)
		}
	}
}

func TestLatestReleaseAsksOncePerDay(t *testing.T) {
	t.Setenv("HC_CREW_STATE", t.TempDir())
	calls := 0
	fetch := func() (string, error) { calls++; return "v0.3.0", nil }
	now := time.Date(2026, 12, 8, 10, 0, 0, 0, time.UTC)

	if got := latestRelease(now, fetch); got != "v0.3.0" || calls != 1 {
		t.Fatalf("first check: got %q after %d calls", got, calls)
	}
	if got := latestRelease(now.Add(23*time.Hour), fetch); got != "v0.3.0" || calls != 1 {
		t.Fatalf("within a day: got %q after %d calls, want cached answer", got, calls)
	}
	if latestRelease(now.Add(25*time.Hour), fetch); calls != 2 {
		t.Fatalf("after a day: %d calls, want 2", calls)
	}
}

func TestLatestReleaseFutureCheckIsStale(t *testing.T) {
	t.Setenv("HC_CREW_STATE", t.TempDir())
	calls := 0
	fetch := func() (string, error) { calls++; return "v0.3.0", nil }
	now := time.Date(2026, 12, 8, 10, 0, 0, 0, time.UTC)
	latestRelease(now.Add(48*time.Hour), fetch) // clock was ahead
	latestRelease(now, fetch)                   // and moved back
	if calls != 2 {
		t.Fatalf("a check dated in the future blocked the next one: %d calls", calls)
	}
}

func TestLatestReleaseOfflineWaitsADay(t *testing.T) {
	t.Setenv("HC_CREW_STATE", t.TempDir())
	calls := 0
	fail := func() (string, error) { calls++; return "", errors.New("offline") }
	now := time.Date(2026, 12, 8, 10, 0, 0, 0, time.UTC)

	if got := latestRelease(now, fail); got != "" {
		t.Fatalf("offline: got %q, want empty", got)
	}
	latestRelease(now.Add(time.Minute), fail)
	if calls != 1 {
		t.Fatalf("a failed check was retried at once: %d calls", calls)
	}
}

func TestCrewTerminals(t *testing.T) {
	m := &Meta{ID: "ab12", MainName: "crew-ab12-main", AdvisorName: "crew-ab12-advisor"}
	ls := []byte(`{"terminals":[
		{"address":"t1","name":"crew-ab12-main","state":"live","labels":{"crew":"ab12"}},
		{"address":"t2","name":"crew-ab12-advisor","state":"live"},
		{"address":"t3","name":"crew-ab12-tests","state":"live"},
		{"address":"t4","name":"crew-ab12-build","state":"finished"},
		{"address":"t5","name":"crew-ab123-main","state":"live"},
		{"address":"t6","name":"crew-cd34-advisor","state":"live"},
		{"address":"t7","state":"live","agent":"hc-crew"},
		{"address":"t8","name":"odd","state":"live","labels":{"crew":"ab12"}}
	]}`)
	got, err := crewTerminals(ls, m)
	if err != nil {
		t.Fatal(err)
	}
	var addrs []string
	for _, c := range got {
		addrs = append(addrs, c.addr)
	}
	want := []string{"t3", "t4", "t2", "t1"} // helpers, advisor, main last
	if len(addrs) != len(want) {
		t.Fatalf("got %v, want %v", addrs, want)
	}
	for i := range want {
		if addrs[i] != want[i] {
			t.Fatalf("got %v, want %v", addrs, want)
		}
	}
	if got[1].live { // t4 is finished: rm only, no kill
		t.Errorf("finished terminal marked live")
	}
}
