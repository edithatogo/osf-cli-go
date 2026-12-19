package main

import (
	"errors"
	"strings"
	"testing"
)

func TestFailedCheckStopsBeforeLaterCommands(t *testing.T) {
	failure := errors.New("native command exited 7")
	var ran []string
	err := runChecks([]check{{name: "first"}, {name: "failed"}, {name: "must not run"}}, func(c check) error {
		ran = append(ran, c.name)
		if c.name == "failed" {
			return failure
		}
		return nil
	})
	if !errors.Is(err, failure) || !strings.Contains(err.Error(), "failed failed") || strings.Join(ran, ",") != "first,failed" {
		t.Fatalf("failure was not propagated immediately: ran=%v err=%v", ran, err)
	}
}

func TestFormattingReportsDriftWithoutWriting(t *testing.T) {
	err := formatted([]string{"first.go", "second.go"}, func(path string) ([]byte, error) {
		if path == "first.go" {
			return []byte("first.go\n"), nil
		}
		t.Fatal("should stop at the formatting failure")
		return nil, nil
	})
	if err == nil || !strings.Contains(err.Error(), "unformatted Go source: first.go") {
		t.Fatalf("formatting drift was not rejected: %v", err)
	}
}

func TestFormattingCommandFailureIsNotAFormattingPass(t *testing.T) {
	failure := errors.New("gofmt failed")
	err := formatted([]string{"first.go"}, func(string) ([]byte, error) { return nil, failure })
	if !errors.Is(err, failure) {
		t.Fatalf("formatter error was hidden: %v", err)
	}
}
