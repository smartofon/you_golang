package lessons

import (
	"fmt"
	"slices"
	"sort"
	"strings"
)

func Lesson_1500859() {
	//lesson
	// var data []int
	// scanner := bufio.NewScanner(os.Stdin)
	// scanner.Scan()
	// input := []byte(scanner.Text())
	// json.Unmarshal(input, &data)
	// fmt.Println(lessons.CountMaxFrequency(data))

	//lesson
	// m := map[string]int{
	// 	"banana":     2,
	// 	"apple":      3,
	// 	"grapefruit": 3,
	// 	"cherry":     3,
	// }

	//m := map[string]int{}

	m := map[string]int{
		"banana":     0,
		"apple":      0,
		"grapefruit": 0,
		"cherry":     0,
	}

	fmt.Println(m)
	fmt.Println(CountVotes(m))
}

func CountVotes(data map[string]int) string {

	result := ""

	if len(data) == 0 {
		result = "Кандидаты потерялись."
	} else {
		result = "Все голоса похищены!"

		m := make(map[int][]string)

		for index, value := range data {
			m[value] = append(m[value], index)
		}

		// вытаскиваем ключи
		keys := make([]int, 0, len(m))

		// Добавляем ключи в слайс
		for k := range m {
			keys = append(keys, k)
		}

		max := slices.Max(keys)

		if max > 0 {
			values := m[max]

			sort.Strings(values)
			//b, _ := json.Marshal(values)
			//result = strings.Replace(string(b), "\",\"", "\", \"", len(values))
			result = strings.Join(values, ", ")
		}
	}

	return result
}
