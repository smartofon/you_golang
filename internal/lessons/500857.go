package lessons

import (
	"encoding/json"
	"fmt"
	"sort"
	"strings"
)

func InvertMap(data map[string]int) map[int][]string {

	m := make(map[int][]string)

	for index, value := range data {
		m[value] = append(m[value], index)
	}

	return m
}

func PrintMap(data map[int][]string) {

	// вытаскиваем ключи
	keys := make([]int, 0, len(data))

	// Добавляем ключи в слайс
	for k := range data {
		keys = append(keys, k)
	}

	sort.Ints(keys)

	newMap := make(map[int][]string)

	for _, k := range keys {
		newMap[int(k)] = data[k]
	}

	fmt.Println("{")
	for index, values := range newMap {
		sort.Strings(values)
		b, _ := json.Marshal(values)
		b1 := strings.Replace(string(b), "\",\"", "\", \"", len(values))
		fmt.Printf("  %d: %s,\n", index, b1)
	}
	fmt.Println("}")

	// Выводим отсортированную карту

}
