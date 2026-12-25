package main

import (
	"encoding/json"
	"errors"
	"slices"
	"testing"
)

type rawMessage string

func (m rawMessage) Bytes() []byte { return []byte(m) }

func TestRun(t *testing.T) {
	got, err := run(
		2,
		&job{Name: "Alice", Message: "first"},
		&job{Name: "Bob", Message: `quotes " and 中文`},
	)
	if err != nil {
		t.Fatalf("run: %v", err)
	}

	slices.Sort(got)
	want := []string{"Hi, Alice, first", `Hi, Bob, quotes " and 中文`}
	if !slices.Equal(got, want) {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestRunInvalidPayload(t *testing.T) {
	_, err := run(1, rawMessage("not json"))
	if _, ok := errors.AsType[*json.SyntaxError](err); !ok {
		t.Fatalf("got error %v, want a JSON syntax error", err)
	}
}
