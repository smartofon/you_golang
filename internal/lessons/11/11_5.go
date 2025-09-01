package lessons

import (
	"fmt"
	"math"
)

func Lesson_11_5() {
	s := Student{
		Name:   "Alex",
		Grades: []int{2, 1, 0, 0},
	}
	fmt.Println(s.Info())
}

type Student struct {
	Name   string
	Grades []int
}

func (s Student) AverageGrade() float64 {
	if len(s.Grades) > 0 {
		sum := 0
		for _, v := range s.Grades {
			sum += v
		}
		avg := float64(sum) / float64(len(s.Grades))
		return math.Round(avg*10) / 10
	}
	return 0
}

func (s Student) Info() string {
	return fmt.Sprintf("Студент %s, средняя оценка: %v.",
		s.Name,
		s.AverageGrade(),
	)
}
