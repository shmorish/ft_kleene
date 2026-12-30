package automaton

// Accepts は DFA に s を1文字ずつ読ませ、受理状態で終われば true を返す。O(|s|)。
func (d DFA) Accepts(s string) bool {
	state := 0
	for _, c := range s {
		next, ok := d.Next[state][c]
		if !ok {
			return false
		}
		state = next
	}
	return d.Finals[state]
}

// IsStrValidForRegex は s 全体が regex に一致するかを返す。
// 最悪 O(2^n) なのは NFA から DFA への変換だけで、照合そのものは O(|s|)。
func IsStrValidForRegex(regex, s string) (bool, error) {
	nfa, err := BuildNFA(regex)
	if err != nil {
		return false, err
	}
	return MinimizeDFA(NFAToDFA(nfa)).Accepts(s), nil
}
