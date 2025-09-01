package lessons

func CountMaxFrequency(data []int) int {

	m := make(map[int]int)
	var old int

	for _, value := range data {
		old = m[value]
		m[value] = old + 1
	}

	var max int = 0

	for _, value := range m {
		if max < value {
			max = value
		}
	}

	return max
}
