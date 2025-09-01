package lessons

import (
	"encoding/json"
	"fmt"
	"strings"
)

var sample1 = `{
		"id": 1,
		"name": "Иван Петров",
		"email": "ivan.petrov@example.com",
		"phone": "+7 999 123-45-67",
		"address": {
			"street": "Улица Ленина",
			"city": "Москва",
			"postalCode": "101000"
		},
		"cart": [
			{
			"product": {
				"id": 1,
				"name": "Ноутбук",
				"description": "Мощный ноутбук для работы и игр",
				"price": 5999,
				"category": "Электроника",
				"brand": "Brand A",
				"rating": 4.5,
				"reviews": 120
			},
			"quantity": 1
			},
			{
			"product": {
				"id": 2,
				"name": "Смартфон",
				"description": "Современный смартфон с отличной камерой",
				"price": 2999,
				"category": "Электроника",
				"brand": "Brand B",
				"rating": 4.7,
				"reviews": 200
			},
			"quantity": 2
			},
			{
			"product": {
				"id": 3,
				"name": "Наушники",
				"description": "Беспроводные наушники с шумоподавлением",
				"price": 7990,
				"category": "Аудио",
				"brand": "Brand C",
				"rating": 4.3,
				"reviews": 80
			},
			"quantity": 1
			}
		]
		}`

func Lesson_11_3() {

	var user User
	json.Unmarshal([]byte(sample1), &user)
	printInfo(user)

}

// User представляет пользователя
type User struct {
	ID      int
	Name    string
	Email   string
	Phone   string
	Address Address
	Cart    []CartItem
}

// Address представляет адрес пользователя
type Address struct {
	Street     string
	City       string
	PostalCode string
}

// CartItem представляет элемент в корзине
type CartItem struct {
	Product  Product
	Quantity int
}

// Product представляет продукт в корзине
type Product struct {
	ID          int
	Name        string
	Description string
	Price       int
	Category    string
	Brand       string
	Rating      float64
	Reviews     int
}

func printInfo(user User) {

	fmt.Printf(
		"Покупатель %s. Телефон: %s. Адрес: г. %s, %s.\n",
		user.Name,
		user.Phone,
		user.Address.City,
		user.Address.Street,
	)

	var isElectro bool = false
	var sum int = 0
	var bProducts []string

	for _, v := range user.Cart {
		if v.Product.Category == "Электроника" {
			isElectro = true
		}
		sum += v.Quantity * v.Product.Price
		if v.Product.Price >= 10000 {
			bProducts = append(bProducts, v.Product.Name)
		}
	}

	printElectro := "не является"
	if isElectro {
		printElectro = "является"
	}

	printB := "отсутствуют"
	if len(bProducts) > 0 {
		printB = strings.Join(bProducts, ", ")
	}

	fmt.Printf("Пользователь %s покупателем электроники.\n", printElectro)
	fmt.Printf("Товары в корзине, где цена 10000 и более: %s.\n", printB)
	fmt.Printf("Общая сумма покупки: %v руб.", sum)

}
