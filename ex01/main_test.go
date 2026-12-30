package main

import "testing"

func TestPowerConcat(t *testing.T) {
	for _, c := range []struct {
		s    string
		m    uint
		want string
	}{
		{"hello world!", 2, "hello world!hello world!"},
		{"abc", 1, "abc"},
		{"abc", 0, ""},
		{"", 5, ""},
		{"あb", 3, "あbあbあb"},
	} {
		if got := PowerConcat(c.s, c.m); got != c.want {
			t.Errorf("PowerConcat(%q, %d) = %q, want %q", c.s, c.m, got, c.want)
		}
	}
}
