package main

import (
	"strings"
	"testing"
	"time"

	"github.com/Juanrar/pomocli/internal/cycle"
)

func TestParseConfigDefaults(t *testing.T) {
	got, _, err := parseArgs(nil)
	if err != nil {
		t.Fatal(err)
	}
	if got != cycle.DefaultConfig() {
		t.Fatalf("got %+v, want %+v", got, cycle.DefaultConfig())
	}
}

func TestParseConfigCustom(t *testing.T) {
	got, _, err := parseArgs([]string{"-focus", "50m", "-short", "10m", "-long", "20m", "-every", "2"})
	if err != nil {
		t.Fatal(err)
	}
	want := cycle.Config{Focus: 50 * time.Minute, Short: 10 * time.Minute, Long: 20 * time.Minute, Every: 2}
	if got != want {
		t.Fatalf("got %+v, want %+v", got, want)
	}
}

func TestParseConfigInvalid(t *testing.T) {
	for _, args := range [][]string{
		{"-focus", "0s"},
		{"-short", "-5m"},
		{"-long", "0s"},
		{"-every", "0"},
	} {
		if _, _, err := parseArgs(args); err == nil {
			t.Errorf("parseArgs(%v) no devolvió error", args)
		}
	}
}

func TestParseArgsTimer(t *testing.T) {
	for arg, want := range map[string]time.Duration{
		"15":    15 * time.Minute,
		"90s":   90 * time.Second,
		"1h30m": 90 * time.Minute,
	} {
		_, got, err := parseArgs([]string{arg})
		if err != nil || got != want {
			t.Errorf("parseArgs(%q) = %v, %v; want %v", arg, got, err, want)
		}
	}
}

func TestParseArgsInvalidTimer(t *testing.T) {
	for _, arg := range []string{"foo", "0", "-5", "0s"} {
		if _, d, err := parseArgs([]string{arg}); err == nil {
			t.Errorf("parseArgs(%q) = %v, sin error", arg, d)
		}
	}
}

func TestParseArgsTimerWithFlags(t *testing.T) {
	for _, args := range [][]string{{"-focus", "10m", "15"}, {"15", "20"}} {
		_, _, err := parseArgs(args)
		if err == nil || !strings.Contains(err.Error(), "argumento inesperado") {
			t.Errorf("parseArgs(%v) = %v", args, err)
		}
	}
}
