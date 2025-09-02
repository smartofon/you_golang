package lessons

import (
	"fmt"
	"strings"
)

func Lesson_7_4() {
	printTable(9)
}

func printTable(n int) {
	for i := 1; i < n+1; i++ {
		var s []string
		for j := 1; j < n+1; j++ {
			s = append(s, fmt.Sprintf("%d x %d = %d", i, j, i*j))
		}
		fmt.Println(strings.Join(s, "\t"))
	}
}
