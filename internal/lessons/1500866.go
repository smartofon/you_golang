package lessons

import "fmt"

func Lesson_1500866() {
	fmt.Println(createGoEvent())
}

type Event struct {
	Title    string
	Date     string
	Location string
}

func createGoEvent() Event {
	return Event{
		Title:    "День рождения Golang",
		Date:     "10 ноября 2009",
		Location: "GoogleLand",
	}
}
