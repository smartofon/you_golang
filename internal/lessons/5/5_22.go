package lessons

import "fmt"

func Lesson_5_22() {
	movePirate(true)
	movePirate(true)
	movePirate(true)
	movePirate(true)
	movePirate(true)
	movePirate(true)
	movePirate(true)
	movePirate(true)
}

var h int = 3
var step int = 0

func movePirate(isTrap bool) {
	if h == 0 {
		return
	}
	step += 1
	fmt.Printf("Пират переместился на плиту %v\n", step)
	if isTrap {
		h -= 1
		if h > 0 {
			fmt.Println("Пират ранен")
		} else {
			fmt.Println("Пират убит")
		}
	}
	if step == 10 && h > 0 {
		fmt.Println("Пират преодолел все ловушки")
	}
}
