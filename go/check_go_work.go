package main

import (
	"fmt"
	"time"
)

func main() {
	user := User{
		Name: "Артур",
		Age:  21,
		Address: Address{
			City:   "Ставрополь",
			Street: "Кулакова",
			House:  "2",
		},
		Products: []Product{
			{
				Name:     "Настольный ПК",
				Price:    75000.0,
				Quantity: 2,
			},
		},
		RegistrationDate: time.Date(
			2026, 12, 12, 12, 12, 0, 0, time.UTC,
		),
	}

	fmt.Println("Исходный пользователь:")
	fmt.Printf("%+v\n", user)

	data := ToMap(user)

	fmt.Println("\nРезультат сериализации:")
	fmt.Printf("%+v\n", data)

	var restoredUser User

	err := FromMap(data, &restoredUser)
	if err != nil {
		fmt.Println("Ошибка восстановления:", err)
		return
	}

	fmt.Println("\nВосстановленный пользователь:")
	fmt.Printf("%+v\n", restoredUser)

	fmt.Println("\nПроверка восстановленных данных:")
	fmt.Println("Имя:", restoredUser.Name)
	fmt.Println("Возраст:", restoredUser.Age)
	fmt.Println("Город:", restoredUser.Address.City)
	fmt.Println("Товар:", restoredUser.Products[0].Name)
}
