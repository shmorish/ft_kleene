package main

import (
	"slices"
	"testing"
)

func TestKleeneStar(t *testing.T) {
	for _, c := range []struct {
		sigma string
		m     int
		want  []string
	}{
		{"ab", 2, []string{"", "a", "aa", "ab", "b", "ba", "bb"}},
		{"ab", 0, []string{""}},
		{"", 3, []string{""}},
		{"a", 3, []string{"", "a", "aa", "aaa"}},
		{"baab", 1, []string{"", "b", "a"}}, // 重複は1回だけ、順序は出現順
		{"あb", 1, []string{"", "あ", "b"}},
	} {
		got, err := KleeneStar(c.sigma, c.m)
		if err != nil || !slices.Equal(got, c.want) {
			t.Errorf("KleeneStar(%q, %d) = %q, %v, want %q", c.sigma, c.m, got, err, c.want)
		}
	}
}

func TestKleeneStarNegative(t *testing.T) {
	if _, err := KleeneStar("ab", -1); err == nil {
		t.Error("KleeneStar(\"ab\", -1): want error")
	}
}

// 語数が Σ n^k (k=0..m) で、同じ単語が2度出ないこと。
func TestKleeneStarCount(t *testing.T) {
	sigma := "abcd"
	for n := 0; n <= len(sigma); n++ {
		want, power := 0, 1 // power = n^m
		for m := 0; m <= 6; m++ {
			want += power
			power *= n
			words, err := KleeneStar(sigma[:n], m)
			if err != nil {
				t.Fatal(err)
			}
			if len(words) != want {
				t.Errorf("n=%d m=%d: %d words, want %d", n, m, len(words), want)
			}
			seen := map[string]bool{}
			for _, w := range words {
				if seen[w] {
					t.Errorf("n=%d m=%d: duplicate %q", n, m, w)
				}
				seen[w] = true
			}
		}
	}
}
