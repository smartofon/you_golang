package lessons

import (
	"fmt"
	"math/rand/v2"
)

func Lesson_7_1() {
	rollDice(7)
}

func rollDice(result int) {
	stop := false
	count := 0
	for !stop {
		count += 1
		v1 := rand.IntN(6) + 1
		v2 := rand.IntN(6) + 1
		sum := v1 + v2

		fmt.Printf("Выпало %v и %v, в сумме %v, ", v1, v2, sum)

		if sum == result {
			stop = true
			fmt.Printf("на это потребовалось %v бросков.\n", count)
		} else {
			fmt.Printf("бросаем еще раз.\n")
		}
	}
}
