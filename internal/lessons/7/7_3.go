package lessons

import (
	"errors"
	"fmt"
	"math/rand/v2"
	"os"
)

func Lesson_7_3() {
	for range 10 {
		random = rand.IntN(100) + 1
		guesses = 0
		result := play()
		if result != random {
			fmt.Printf("Неверный ответ. Было загадано число %d, а в ответе получили число %d\n", random, result)
			os.Exit(-1)
		} else {
			fmt.Printf("Верный ответ. Было загадано число %d, а в ответе получили число %d\n", random, result)
		}
	}
}

var guesses int
var random int

func guess(num int) (int, error) {
	if guesses >= 6 {
		return 0, errors.New("too many attempts")
	}
	guesses++
	if num > random {
		return -1, nil
	}
	if num < random {
		return 1, nil
	}
	return 0, nil
}

func play() int {

	leftPointer := 1
	rightPointer := 100
	midPointer := 0

	for leftPointer <= rightPointer {
		midPointer = int((leftPointer + rightPointer) / 2)
		v, err := guess(midPointer)
		if err == nil {
			if v == 0 {
				return midPointer
			} else if v > 0 {
				leftPointer = midPointer + 1
			} else {
				rightPointer = midPointer - 1
			}
		} else {
			break
		}
	}
	return midPointer
}
