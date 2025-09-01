package lessons

import "maps"

func Lesson_1500861(m1, m2 map[string]int) map[string]int {
	return MergeMaps(m1, m2)
}

func MergeMaps(m1, m2 map[string]int) map[string]int {

	newM1 := maps.Clone(m1)

	maps.Copy(newM1, m2)

	for index, _ := range newM1 {
		newM1[index] = m1[index] + m2[index]
	}

	return newM1
}
