package lessons

import (
	"maps"
	"slices"
)

func Lesson_1500860(m1, m2 map[string][]int) bool {
	return CompareMaxValues(m1, m2)
}

func CompareMaxValues(m1, m2 map[string][]int) bool {

	result := maps.EqualFunc(m1, m2, func(v1, v2 []int) bool {

		if len(v1) == 0 && len(v2) == 0 {
			return true
		}

		if len(v1) > 0 && len(v2) > 0 {
			max1 := slices.Max(v1)
			max2 := slices.Max(v2)
			return max1 == max2
		} else {
			return false
		}

	})

	return result
}
