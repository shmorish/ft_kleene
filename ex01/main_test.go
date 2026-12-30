package main

import "testing"

func TestPowerConcat(t *testing.T) {
	for _, c := range []struct {
		s    string
		m    int
		want string
	}{
		{"hello world!", 2, "hello world!hello world!"},
		{"abc", 1, "abc"},
		{"abc", 0, ""},
		{"", 5, ""},
		{"あb", 3, "あbあbあb"},
	} {
		got, err := PowerConcat(c.s, c.m)
		if err != nil || got != c.want {
			t.Errorf("PowerConcat(%q, %d) = %q, %v, want %q", c.s, c.m, got, err, c.want)
		}
	}
}

func TestPowerConcatNegative(t *testing.T) {
	if _, err := PowerConcat("a", -1); err == nil {
		t.Error("PowerConcat(\"a\", -1): want error")
	}
}
