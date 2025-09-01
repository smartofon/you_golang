package lessons

import "fmt"

func Lesson_5_15() {
	fmt.Println(isWeekend(Sunday))
}

type Day int

const (
	_ Day = iota
	Monday
	Tuesday
	Wednesday
	Thursday
	Friday
	Saturday
	Sunday
)

func isWeekend(d Day) bool {
	return d == 6 || d == 7
}
