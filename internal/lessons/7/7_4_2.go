package lessons

import (
	"fmt"
	"strings"
)

func Lesson_7_4_2() {
	printDiamond(4)
}

func printDiamond(n int) {
	fmt.Println("Мой бриллиант:")
	if n == 1 {
		fmt.Println("#")
		return
	}
	for i := 0; i < n; i++ {
		spacesBefore := n - 1 - i
		fmt.Print(strings.Repeat(" ", spacesBefore))
		fmt.Print("#")
		if i > 0 {
			spacesBetween := 2*i - 1
			fmt.Print(strings.Repeat(" ", spacesBetween))
			fmt.Print("#")
		}
		fmt.Println()
	}
	for i := n - 2; i >= 0; i-- {
		spacesBefore := n - 1 - i
		fmt.Print(strings.Repeat(" ", spacesBefore))
		fmt.Print("#")
		if i > 0 {
			spacesBetween := 2*i - 1
			fmt.Print(strings.Repeat(" ", spacesBetween))
			fmt.Print("#")
		}
		fmt.Println()
	}
}
