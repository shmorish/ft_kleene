package main

import "testing"

func TestConcat(t *testing.T) {
	for _, c := range [][3]string{{"hello ", "world!", "hello world!"}, {"", "a", "a"}, {"a", "", "a"}, {"", "", ""}} {
		if got := Concat(c[0], c[1]); got != c[2] {
			t.Errorf("Concat(%q, %q) = %q, want %q", c[0], c[1], got, c[2])
		}
	}
}
