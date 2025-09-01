package lessons

import "fmt"

func Lesson_7_2() {
	PrintReplaced("привет привет улет пуза")
}

func PrintReplaced(input string) {

	new := ""

	for _, v := range input {
		//fmt.Printf("%v %v\n", i, string(v))
		addC := string(v)
		if addC == "у" {
			addC = "а"
		}
		new += addC
	}

	fmt.Println(new)

}
