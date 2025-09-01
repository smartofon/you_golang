package lessons

import (
	"fmt"
	"maps"
)

func Lesson_1500862() {

	m := map[string][]int{
		"b": {4, 0, 1},
		"a": {6, 6, 6},
		"c": {1, 1, 1},
	}

	fmt.Println(RemoveSlicesBySum(m))
}

func RemoveSlicesBySum(m map[string][]int) map[string][]int {

	maps.DeleteFunc(m, func(key string, values []int) bool {
		sum := 0
		for _, v := range values {
			sum += v
		}
		if sum > 6 {
			return true
		}
		return false
	})

	return m
}
