package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

// PowerConcat は s を m 回連結した s^m を返す。時間・空間とも O(|s| * m)。
// += だと毎回それまでの全体をコピーして O(|s| * m²) になるので、Builder に追記する。
func PowerConcat(s string, m uint) string {
	var b strings.Builder
	for i := uint(0); i < m; i++ {
		b.WriteString(s)
	}
	return b.String()
}

func main() {
	if len(os.Args) == 1 {
		s := "hello world!"
		for _, m := range []uint{2, 1, 0} {
			fmt.Printf("power_concat(%q, %d) -> %q\n", s, m, PowerConcat(s, m))
		}
		return
	}
	if len(os.Args) != 3 {
		usage()
	}
	m, err := strconv.ParseUint(os.Args[2], 10, 0) // 負の数もここで弾く
	if err != nil {
		usage()
	}
	fmt.Printf("%q\n", PowerConcat(os.Args[1], uint(m)))
}

func usage() {
	fmt.Fprintln(os.Stderr, "usage: ex01 [s m]  (m: integer >= 0)")
	os.Exit(1)
}
