package main

import (
	"log/slog"
	"testing"
	"time"
)

func TestEnvInt(t *testing.T) {
	tests := []struct {
		name    string
		val     string
		want    int
		wantErr bool
	}{
		{name: "unset uses fallback", val: "", want: 7},
		{name: "valid", val: "42", want: 42},
		{name: "not a number", val: "abc", wantErr: true},
		{name: "zero", val: "0", wantErr: true},
		{name: "negative", val: "-1", wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Setenv("TEST_ENV_INT", tt.val)
			got, err := envInt("TEST_ENV_INT", 7)
			if (err != nil) != tt.wantErr {
				t.Fatalf("err: got %v, wantErr %v", err, tt.wantErr)
			}
			if !tt.wantErr && got != tt.want {
				t.Errorf("got %d, want %d", got, tt.want)
			}
		})
	}
}

func TestEnvDuration(t *testing.T) {
	tests := []struct {
		name    string
		val     string
		want    time.Duration
		wantErr bool
	}{
		{name: "unset uses fallback", val: "", want: 15 * time.Minute},
		{name: "valid", val: "30m", want: 30 * time.Minute},
		{name: "not a duration", val: "15", wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Setenv("TEST_ENV_DURATION", tt.val)
			got, err := envDuration("TEST_ENV_DURATION", 15*time.Minute)
			if (err != nil) != tt.wantErr {
				t.Fatalf("err: got %v, wantErr %v", err, tt.wantErr)
			}
			if !tt.wantErr && got != tt.want {
				t.Errorf("got %s, want %s", got, tt.want)
			}
		})
	}
}

func TestParseLogLevel(t *testing.T) {
	for in, want := range map[string]slog.Level{
		"": slog.LevelInfo, "info": slog.LevelInfo, "DEBUG": slog.LevelDebug,
		" warn ": slog.LevelWarn, "error": slog.LevelError,
	} {
		got, err := parseLogLevel(in)
		if err != nil || got != want {
			t.Errorf("parseLogLevel(%q) = %v, %v; want %v", in, got, err, want)
		}
	}
	if _, err := parseLogLevel("verbose"); err == nil {
		t.Error("want error for unknown level")
	}
}

func TestEnvProxyHops(t *testing.T) {
	for value, want := range map[string]int{"": 0, "0": 0, "1": 1, "10": 10, "-1": -1, "11": -1, "x": -1} {
		t.Setenv("TEST_ENV_HOPS", value)
		got, err := envProxyHops("TEST_ENV_HOPS")
		if (err != nil) != (want == -1) || (err == nil && got != want) {
			t.Errorf("%q: got %d, %v, want %d", value, got, err, want)
		}
	}
}
