package automaton

// MinimizeDFA は等価な最小の DFA を返す（Hopcroft 法）。
// 「どの文字列を続けて読んでも受理結果が同じ」状態どうしを1つにまとめる。
// 文字数を定数とみなして、時間 O(n log n)、空間 O(n)。
func MinimizeDFA(dfa DFA) DFA {
	next := completeTransitions(dfa)
	return mergeBlocks(dfa, next, findBlocks(dfa, next))
}

// completeTransitions は、欠けた遷移を死状態（番号 n）に向けた表 next[文字の番号][状態] を返す。
// 「遷移が無い」と「二度と受理されない状態へ進む」は同じ意味なので、
// 死状態を足しておけば、遷移の有無を特別扱いせずに比べられる。O(n)。
func completeTransitions(dfa DFA) [][]int {
	dead := len(dfa.Next)
	next := make([][]int, len(dfa.Alphabet))
	for c, letter := range dfa.Alphabet {
		next[c] = make([]int, dead+1)
		next[c][dead] = dead
		for s := range dfa.Next {
			to, ok := dfa.Next[s][letter]
			if !ok {
				to = dead
			}
			next[c][s] = to
		}
	}
	return next
}

// reverseTransitions は previous[状態] = 遷移元の一覧 を返す。O(n)。
func reverseTransitions(next []int) [][]int {
	previous := make([][]int, len(next))
	for from, to := range next {
		previous[to] = append(previous[to], from)
	}
	return previous
}

// partition は状態のブロック分け。states にはブロックごとに連続して状態を並べ、
// ブロック b は states[start[b]:end[b]] にある。
// 並べ替えだけで分割できるので、動かす状態の数に比例した時間で済む。
type partition struct {
	states   []int // 状態をブロック順に並べたもの
	position []int // position[状態] = states の中の位置
	blockOf  []int // blockOf[状態] = 所属ブロック
	start    []int
	end      []int
	marked   []int  // marked[b] = ブロック b の先頭に集めた状態の数
	waiting  []int  // 分割の基準としてこれから使うブロック
	queued   []bool // queued[b] = b が waiting にあるか
}

// newPartition は全状態が1つのブロックに入った状態から始める。O(n)。
func newPartition(count int) *partition {
	p := &partition{
		states:   make([]int, count),
		position: make([]int, count),
		blockOf:  make([]int, count),
		start:    []int{0},
		end:      []int{count},
		marked:   []int{0},
		waiting:  []int{0},
		queued:   []bool{true},
	}
	for s := range p.states {
		p.states[s] = s
		p.position[s] = s
	}
	return p
}

// findBlocks は等価な状態が同じブロックに入る分け方を求める。
//
// ブロック B と文字 c を選び、「c で B に入る状態」と「入らない状態」が同居する
// ブロックを割る。これを割れなくなるまで繰り返す。
// ある状態を含むブロックが再び取り出されるとき、その大きさは前回の半分以下なので、
// 各状態が基準に使われるのは O(log n) 回。全体で O(n log n)。
func findBlocks(dfa DFA, next [][]int) *partition {
	p := newPartition(len(dfa.Next) + 1)
	previous := make([][][]int, len(next))
	for c := range next {
		previous[c] = reverseTransitions(next[c])
	}

	// 最初の区別は、空文字列を受理するかどうか、つまり受理状態かどうか。
	var finals []int
	for s := range dfa.Next {
		if dfa.Finals[s] {
			finals = append(finals, s)
		}
	}
	p.split(finals)

	for len(p.waiting) > 0 {
		splitter := p.takeWaiting()
		for c := range previous {
			var sources []int
			for _, to := range splitter {
				sources = append(sources, previous[c][to]...)
			}
			p.split(sources)
		}
	}
	return p
}

// takeWaiting は待ち行列からブロックを1つ取り出し、中身のコピーを返す。
// 処理中にそのブロック自身が割れても、残りの文字は取り出した時点の中身で調べるため。
func (p *partition) takeWaiting() []int {
	last := len(p.waiting) - 1
	b := p.waiting[last]
	p.waiting = p.waiting[:last]
	p.queued[b] = false
	return append([]int{}, p.states[p.start[b]:p.end[b]]...)
}

// split は各ブロックを「chosen に含まれる状態」と「それ以外」に割る。
// chosen に重複は無い（DFA なので、1つの文字での遷移先は1状態につき1つ）。
// ブロック全体は走査しないので O(|chosen|)。
func (p *partition) split(chosen []int) {
	var touched []int
	for _, s := range chosen {
		b := p.blockOf[s]
		if p.marked[b] == 0 {
			touched = append(touched, b)
		}
		p.moveTo(s, p.start[b]+p.marked[b])
		p.marked[b]++
	}
	for _, b := range touched {
		p.cutMarked(b)
	}
}

// moveTo は状態 s を states の位置 i に移し、そこにいた状態と入れ替える。O(1)。
func (p *partition) moveTo(s, i int) {
	other, old := p.states[i], p.position[s]
	p.states[i], p.states[old] = s, other
	p.position[s], p.position[other] = i, old
}

// cutMarked はブロック b の先頭に集めた状態を、新しいブロックとして切り離す。
// 時間は切り離す状態の数に比例する。
func (p *partition) cutMarked(b int) {
	middle := p.start[b] + p.marked[b]
	p.marked[b] = 0
	if middle == p.end[b] {
		return // 全員が選ばれたので、区別は生まれない
	}
	created := len(p.start)
	p.start = append(p.start, p.start[b])
	p.end = append(p.end, middle)
	p.marked = append(p.marked, 0)
	p.queued = append(p.queued, false)
	p.start[b] = middle
	for _, s := range p.states[p.start[created]:middle] {
		p.blockOf[s] = created
	}

	// b が待っているなら、割れた両方を使う必要があるので新しい方も足す。
	// b が処理済みなら、b 全体への遷移の有無はもう区別してある。片方に入るかが
	// 分かればもう片方も決まるので、小さい方だけでよい。これが log n の理由。
	add := created
	if !p.queued[b] && p.end[b]-p.start[b] < p.end[created]-p.start[created] {
		add = b
	}
	p.waiting = append(p.waiting, add)
	p.queued[add] = true
}

// mergeBlocks は1ブロックを1状態にした DFA を作る。
// 初期状態から幅優先で番号を振るので、到達できない状態は自然に落ちる。
// 死状態のブロックへの遷移は「遷移なし」に戻す。初期状態が死状態と等価なら
// （何も受理しない DFA）、遷移の無い状態1つだけが残る。O(n)。
func mergeBlocks(dfa DFA, next [][]int, p *partition) DFA {
	result := DFA{Alphabet: dfa.Alphabet, Finals: map[int]bool{}}
	dead := p.blockOf[len(dfa.Next)]
	order := []int{p.blockOf[0]} // 見つけた順のブロック。添字が新しい状態番号
	number := map[int]int{order[0]: 0}
	for i := 0; i < len(order); i++ {
		s := p.states[p.start[order[i]]] // 中身は全て等価なので、代表1つを見れば足りる
		if dfa.Finals[s] {
			result.Finals[i] = true
		}
		edges := map[rune]int{}
		for c, letter := range dfa.Alphabet {
			to := p.blockOf[next[c][s]]
			if to == dead {
				continue
			}
			if _, seen := number[to]; !seen {
				number[to] = len(order)
				order = append(order, to)
			}
			edges[letter] = number[to]
		}
		result.Next = append(result.Next, edges)
	}
	return result
}
