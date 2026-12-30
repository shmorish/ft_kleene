package main

import "testing"

func TestLevenshteinDistance(t *testing.T) {
	for _, c := range []struct {
		s1, s2 string
		want   int
	}{
		{"kitten", "sitting", 3},
		{"flaw", "lawn", 2},
		{"intention", "execution", 5},
		{"saturday", "sunday", 3},
		{"", "", 0},
		{"", "abc", 3},
		{"abc", "abc", 0},
		{"ab", "ba", 2},
		{"こんにちは", "こんばんは", 2},
		{"猫", "犬", 1},
		{"日本", "", 2},
	} {
		if got := LevenshteinDistance(c.s1, c.s2); got != c.want {
			t.Errorf("LevenshteinDistance(%q, %q) = %d, want %d", c.s1, c.s2, got, c.want)
		}
		// 挿入と削除は逆の操作なので、引数を入れ替えても距離は同じ。
		if got := LevenshteinDistance(c.s2, c.s1); got != c.want {
			t.Errorf("LevenshteinDistance(%q, %q) = %d, want %d", c.s2, c.s1, got, c.want)
		}
	}
}

// naive は定義どおりの再帰。指数時間なので短い文字列の答え合わせにだけ使う。
func naive(a, b []rune) int {
	if len(a) == 0 {
		return len(b)
	}
	if len(b) == 0 {
		return len(a)
	}
	if a[0] == b[0] {
		return naive(a[1:], b[1:])
	}
	best := naive(a[1:], b[1:])
	if d := naive(a[1:], b); d < best {
		best = d
	}
	if d := naive(a, b[1:]); d < best {
		best = d
	}
	return best + 1
}

func TestLevenshteinDistanceMatchesNaive(t *testing.T) {
	// a, b, あ から作れる長さ4以下の全文字列（121個）を総当たりで比べる。
	words := []string{""}
	for i := 0; i < len(words); i++ {
		if len([]rune(words[i])) < 4 {
			words = append(words, words[i]+"a", words[i]+"b", words[i]+"あ")
		}
	}
	for _, s1 := range words {
		for _, s2 := range words {
			got, want := LevenshteinDistance(s1, s2), naive([]rune(s1), []rune(s2))
			if got != want {
				t.Fatalf("LevenshteinDistance(%q, %q) = %d, want %d", s1, s2, got, want)
			}
		}
	}
}
