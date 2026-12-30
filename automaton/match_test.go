package automaton

import (
	"regexp"
	"testing"
)

// words は alphabet 上の長さ max 以下の全文字列を返す。
func words(alphabet string, max int) []string {
	all := []string{""}
	for i := 0; i < len(all); i++ {
		if len(all[i]) < max {
			for _, c := range alphabet {
				all = append(all, all[i]+string(c))
			}
		}
	}
	return all
}

// 長さ5以下の全ての正規表現について、標準の regexp と結果を突き合わせる。
func TestMatchAgainstRegexp(t *testing.T) {
	inputs := words("abc", 5)
	for _, regex := range words("ab*+", 5) {
		nfa, err := BuildNFA(regex)
		if err != nil {
			continue // 先頭や連続の演算子。エラーになることは TestBuildNFAErrors で確かめる
		}
		want := regexp.MustCompile(`\A(?:` + regex + `)\z`)
		dfa := NFAToDFA(nfa)
		small := MinimizeDFA(dfa)
		for _, s := range inputs {
			if w := want.MatchString(s); dfa.Accepts(s) != w || small.Accepts(s) != w {
				t.Fatalf("regex %q, s %q: want %v, dfa %v, minimized %v", regex, s, w, dfa.Accepts(s), small.Accepts(s))
			}
		}
	}
}

func TestIsStrValidForRegex(t *testing.T) {
	for _, c := range []struct {
		regex, s string
		want     bool
	}{
		{"ab+", "a", false}, {"ab+", "abb", true}, {"", "", true}, {"", "a", false},
		{"a+ b*", "aa ", true}, {"a", "a\n", false}, {"a*", "é", false},
	} {
		got, err := IsStrValidForRegex(c.regex, c.s)
		if err != nil || got != c.want {
			t.Errorf("(%q, %q) = %v, %v, want %v", c.regex, c.s, got, err, c.want)
		}
	}
	if _, err := IsStrValidForRegex("+a", "a"); err == nil {
		t.Error("先頭の演算子はエラーになるはず")
	}
}
