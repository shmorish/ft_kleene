package main

import (
	"fmt"
	"os"
)

// MyCsgAcceptor は s が a^n b^n c^n (n≧0) かを、線形拘束オートマトンを真似て判定する。
// 使う変数は int 1つ (i = 読み取りヘッド) と、長さ n 固定のテープだけ。
// 個数は数えず、a,b,c を1つずつ組にして X,Y,Z で消していく。
// オートマトンの状態は変数に持たず、「コードのどこを実行中か」で表す。
//
// 時間 O(n²): 最大 n/3 周で、1周ごとにテープを O(n) 往復する。空間 O(n): テープのみ。
func MyCsgAcceptor(s string) bool {
	tape := []byte(s)

	// 入力に X,Y,Z が混ざると自分で書いた記号と区別できず、誤って受理するので先に弾く。
	i := 0
	for i < len(tape) {
		if tape[i] != 'a' && tape[i] != 'b' && tape[i] != 'c' {
			return false
		}
		i++
	}

	i = 0
	for i < len(tape) && tape[i] == 'a' {
		tape[i] = 'X'
		i++

		// 最初の b を探す。飛ばすのは a と Y だけなので、b より前に c があれば失敗する。
		for i < len(tape) && (tape[i] == 'a' || tape[i] == 'Y') {
			i++
		}
		if i == len(tape) || tape[i] != 'b' {
			return false
		}
		tape[i] = 'Y'
		i++

		// 最初の c を探す。飛ばすのは b と Z だけなので、c より前に a があれば失敗する。
		for i < len(tape) && (tape[i] == 'b' || tape[i] == 'Z') {
			i++
		}
		if i == len(tape) || tape[i] != 'c' {
			return false
		}
		tape[i] = 'Z'

		// 左へ X まで戻り、その右隣から次の周を始める。
		// この周で X を書いているので必ず見つかり、範囲外には出ない。
		for tape[i] != 'X' {
			i--
		}
		i++
	}

	// a が無くなった。残りが Y…YZ…Z だけなら、余った b や c は無い。
	for i < len(tape) && tape[i] == 'Y' {
		i++
	}
	for i < len(tape) && tape[i] == 'Z' {
		i++
	}
	return i == len(tape)
}

func main() {
	if len(os.Args) == 2 {
		fmt.Println(MyCsgAcceptor(os.Args[1]))
		return
	}
	if len(os.Args) != 1 {
		fmt.Fprintln(os.Stderr, "usage: ex11 [s]")
		os.Exit(1)
	}
	for _, s := range []string{"aabbcc", "aabc", "", "abc", "abcc", "abcabc", "XYZ"} {
		fmt.Printf("my_csg_acceptor(%q) -> %t\n", s, MyCsgAcceptor(s))
	}
}
