package main

import (
	"fmt"
	"os"
)

// MyRgAcceptor は s 全体が ab(a|b)aaa(a|b)*ab に一致するか判定する。
// 時間 O(n)、追加の空間 O(1)。変数は走査用の i だけ。
//
// DFA（開始 q0、受理 q8。書いていない遷移は死状態 = return false）:
//
//	q0 --a--> q1 --b--> q2 --a,b--> q3 --a--> q4 --a--> q5 --a--> q6
//
//	q6 --a--> q7    q6 --b--> q6    (q6: 末尾が "a" でも "ab" でもない)
//	q7 --a--> q7    q7 --b--> q8    (q7: 末尾が "a")
//	q8 --a--> q7    q8 --b--> q6    (q8: 末尾が "ab"、受理)
//
// q6 以降の「末尾」は、先頭6文字より後ろの部分だけで考える。
// 今の状態は変数に持たず、コードのどこを実行中かで表す。
func MyRgAcceptor(s string) bool {
	// q0 -> q6: 先頭6文字は ab(a|b)aaa
	if len(s) < 6 || s[0] != 'a' || s[1] != 'b' || (s[2] != 'a' && s[2] != 'b') ||
		s[3] != 'a' || s[4] != 'a' || s[5] != 'a' {
		return false
	}
	i := 6
	for {
		// q6: b の間はとどまり、a で q7 へ
		for i < len(s) && s[i] == 'b' {
			i++
		}
		if i == len(s) || s[i] != 'a' {
			return false
		}
		i++
		// q7: a の間はとどまり、b で q8 へ
		for i < len(s) && s[i] == 'a' {
			i++
		}
		if i == len(s) || s[i] != 'b' {
			return false
		}
		i++
		// q8: ここで終われば受理。続きがあれば遷移は q6 と同じなので先頭へ戻る
		if i == len(s) {
			return true
		}
	}
}

func main() {
	if len(os.Args) == 2 {
		fmt.Println(MyRgAcceptor(os.Args[1]))
		return
	}
	if len(os.Args) != 1 {
		fmt.Fprintln(os.Stderr, "usage: ex05 [s]")
		os.Exit(1)
	}
	for _, s := range []string{"abbaaabab", "abaaaab", "abaaaaab", "abbaaaabb", "abbaaacab", ""} {
		fmt.Printf("my_rg_acceptor(%q) -> %t\n", s, MyRgAcceptor(s))
	}
}
