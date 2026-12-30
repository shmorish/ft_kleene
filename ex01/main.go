package main

import (
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
)

// PowerConcat は s を m 回連結した s^m を返す。時間・空間とも O(|s| * m)。
// += だと毎回それまでの全体をコピーして O(|s| * m²) になるので、Builder に追記する。
func PowerConcat(s string, m int) (string, error) {
	if m < 0 {
		return "", errors.New("m must be >= 0")
	}
	var b strings.Builder
	for i := 0; i < m; i++ {
		b.WriteString(s)
	}
	return b.String(), nil
}

func main() {
	if len(os.Args) == 1 {
		s := "hello world!"
		for _, m := range []int{2, 1, 0, -1} {
			word, err := PowerConcat(s, m)
			if err != nil {
				fmt.Printf("power_concat(%q, %d) -> error: %v\n", s, m, err)
				continue
			}
			fmt.Printf("power_concat(%q, %d) -> %q\n", s, m, word)
		}
		return
	}
	if len(os.Args) != 3 {
		usage()
	}
	m, err := strconv.Atoi(os.Args[2])
	if err != nil {
		usage()
	}
	word, err := PowerConcat(os.Args[1], m)
	if err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		usage()
	}
	fmt.Printf("%q\n", word)
}

func usage() {
	fmt.Fprintln(os.Stderr, "usage: ex01 [s m]  (m: integer >= 0)")
	os.Exit(1)
}
