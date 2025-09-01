package lessons

import (
	"errors"
	"fmt"
	"math/rand"
	"slices"
	"strings"
	"time"
	"unicode/utf8"
)

type User struct {
	FirstName         string
	LastName          string
	BirthYear         int
	FavoriteLanguages []string
}

func Lesson_11_6() {

	u := User{
		FirstName:         "Alex",
		LastName:          "Kova",
		BirthYear:         1976,
		FavoriteLanguages: []string{"Russian", "PHP", "Go", "Python"},
	}

	fmt.Println(u.SecretIdentity())
	fmt.Println(u.Age())
	fmt.Printf("%+v\n", u)
	s := u.AddFavoriteLanguage("Example")
	fmt.Println(s)
	fmt.Printf("%+v", u)
	s = u.AddFavoriteLanguage("")
	fmt.Println(s)
	fmt.Printf("%+v\n", u)
	s = u.AddFavoriteLanguage("PHP")
	fmt.Println(s)
	fmt.Printf("%+v\n", u)

	s = u.RemoveFavoriteLanguage("PHP")
	fmt.Println(s)
	fmt.Printf("%+v\n", u)
	s = u.RemoveFavoriteLanguage("Rust")
	fmt.Println(s)
	fmt.Printf("%+v\n", u)

	s2, error := u.RandomFavoriteLanguage()
	fmt.Println(s2)
	if error != nil {
		fmt.Println(error.Error())
	}
	fmt.Printf("%+v\n", u)
	fmt.Println(u.GenerateProfile())

	s = u.UpdateName("Algoritm", "Vesna")
	fmt.Println(s)
	fmt.Printf("%+v\n", u)

}

func (u User) SecretIdentity() string {
	id, _ := utf8.DecodeRuneInString(u.FirstName)
	v, _ := utf8.DecodeRuneInString(u.LastName)
	result := fmt.Sprintf("%s%s%v", string(id), string(v), rand.Intn(100)+1)
	return result
}

func (u User) Age() int {
	return time.Now().Year() - u.BirthYear
}

func (u *User) AddFavoriteLanguage(language string) error {
	if len(language) > 0 {
		if slices.Index(u.FavoriteLanguages, language) >= 0 {
			return errors.New("duplicate")
		} else {
			u.FavoriteLanguages = append(u.FavoriteLanguages, language)
			return nil
		}
	} else {
		return errors.New("empty language name")
	}
}

func (u *User) RemoveFavoriteLanguage(language string) error {
	index := slices.Index(u.FavoriteLanguages, language)
	if index >= 0 {
		s1 := append(u.FavoriteLanguages[:index], u.FavoriteLanguages[index+1:]...)
		u.FavoriteLanguages = s1
		return nil
	} else {
		return errors.New("not found")
	}
}

func (u User) IsProgrammingLanguageFavorite(language string) bool {
	return slices.Index(u.FavoriteLanguages, language) >= 0
}

func (u User) RandomFavoriteLanguage() (string, error) {
	if len(u.FavoriteLanguages) > 0 {
		r := rand.Intn(len(u.FavoriteLanguages))
		return u.FavoriteLanguages[r], nil
	} else {
		return "", errors.New("no options")
	}
}

func (u User) GenerateProfile() string {
	result := fmt.Sprintf("Имя: %s.\n", u.FirstName)
	result = result + fmt.Sprintf("Фамилия: %s.\n", u.LastName)
	result = result + fmt.Sprintf("Возраст: %v.\n", u.Age())
	s := strings.Join(u.FavoriteLanguages, ", ")
	result = result + fmt.Sprintf("Список любимых языков программирования: [%v].", s)
	return result
}

func (u *User) UpdateName(firstName, lastName string) error {
	if len(firstName) > 0 && len(lastName) > 0 {
		r1, _ := utf8.DecodeRuneInString(firstName)
		r2, _ := utf8.DecodeRuneInString(lastName)
		s1 := string(r1)
		s2 := string(r2)
		if strings.ToUpper(s1) == s1 && strings.ToUpper(s2) == s2 {
			u.FirstName = firstName
			u.LastName = lastName
			return nil
		} else {
			return errors.New("invalid data")
		}
	} else {
		return errors.New("empty data")
	}
}
