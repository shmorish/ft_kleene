package main

import (
	"fmt"
	"os"
)

// PalindromeAcceptor は s が回文かを、非決定性プッシュダウンオートマトンを真似て判定する。
// 使う変数は int 1つ (i) とスタック1つだけ。
//
// 中央がどこかは読んでいる途中では分からないので、各位置で「ここが中央」と仮定した経路を全部試す。
// len(s) は「入力の終わりに着いたか」の判定だけに使い、中央の計算には使わない。
//
// 課題のアルファベットは {a,b,c,d} だが、例では "racecar" が true なので、
// 例を優先して文字の種類は制限しない。文字はバイト単位で比べる。
//
// 時間 O(n²): n 個の位置それぞれで O(n) の照合を2回。空間 O(n): スタックは最大 n 文字。
func PalindromeAcceptor(s string) bool {
	var stack []byte
	i := 0
	for i < len(s) {
		// 偶数長: s[i] の直前が中央。ここから照合する。
		// 奇数長: s[i] 自身が中央。対になる文字がないので飛ばして照合する。
		if matchRest(s, i, stack) || matchRest(s, i+1, stack) {
			return true
		}
		stack = append(stack, s[i]) // まだ前半だと仮定して積む
		i++
	}
	// 1文字でもあればスタックに残っているので false。空文字列だけがここで true になる。
	return len(stack) == 0
}

// matchRest は s[i:] を1文字読むたびに pop して比べ、入力とスタックが同時に尽きれば true を返す。
// 時間 O(n)、追加の空間 O(1)。
//
// スライスは値渡しで、pop は手元の長さを縮めるだけ。中身は書き換えないので
// 呼び出し元のスタックは壊れず、経路ごとのコピーは要らない。
func matchRest(s string, i int, stack []byte) bool {
	for i < len(s) {
		if len(stack) == 0 || stack[len(stack)-1] != s[i] {
			return false
		}
		stack = stack[:len(stack)-1]
		i++
	}
	return len(stack) == 0
}

func main() {
	if len(os.Args) == 2 {
		fmt.Println(PalindromeAcceptor(os.Args[1]))
		return
	}
	if len(os.Args) != 1 {
		fmt.Fprintln(os.Stderr, "usage: ex10 [s]")
		os.Exit(1)
	}
	for _, s := range []string{"racecar", "42", "", "a", "abba", "abcba", "abca"} {
		fmt.Printf("palindrome_acceptor(%q) -> %t\n", s, PalindromeAcceptor(s))
	}
}
