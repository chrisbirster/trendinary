package httpbudget

import (
	"errors"
	"strings"
	"testing"
	"time"
)

func TestReadAllBudget(t *testing.T) {
	if b, err := ReadAll(strings.NewReader("abcd"), 4); err != nil || string(b) != "abcd" {
		t.Fatalf("boundary: %q %v", b, err)
	}
	if _, err := ReadAll(strings.NewReader("abcde"), 4); !errors.Is(err, ErrResponseTooLarge) {
		t.Fatalf("overflow: %v", err)
	}
}

func TestDecodeJSONBudget(t *testing.T) {
	var value map[string]string
	if err := DecodeJSON(strings.NewReader(`{"a":"b"}`), &value); err != nil || value["a"] != "b" {
		t.Fatalf("valid JSON: %v %v", value, err)
	}
	if err := DecodeJSON(strings.NewReader(`{"a":"b"} {}`), &value); err == nil {
		t.Fatal("accepted trailing JSON")
	}
	if err := DecodeJSON(strings.NewReader(`{"a":"`+strings.Repeat("x", MaxJSONBytes)+`"}`), &value); !errors.Is(err, ErrResponseTooLarge) {
		t.Fatalf("overflow: %v", err)
	}
}

func TestClientPools(t *testing.T) {
	a, b := NewClient(time.Second), NewClient(2*time.Second)
	if a.Transport != b.Transport || a.Timeout != time.Second || b.Timeout != 2*time.Second {
		t.Fatal("discovery pool or timeouts changed")
	}
	if NewStreamClient().Timeout != 0 {
		t.Fatal("stream has an overall timeout")
	}
}
