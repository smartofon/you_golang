package lessons

import (
	"fmt"
	"strconv"
)

func Lesson_5_18() {
	fmt.Println(sumOfDigits(787878))
	fmt.Println(sumOfDigits(1000001))
	fmt.Println(sumOfDigits(-1000001))
}

func sumOfDigits(n int) int {
	s := strconv.Itoa(n)
	sum := 0
	for _, cifer := range s {
		v, _ := strconv.Atoi(string(cifer))
		sum += v
	}
	return sum
}
