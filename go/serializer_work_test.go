package main

import (
	"testing"
	"time"
)

func TestSerializationAndFactory(t *testing.T) {
	product := Product{
		Name:     "Настольный ПК",
		Price:    75000,
		Quantity: 2,
	}

	user := User{
		Name: "Артур",
		Age:  21,
		Address: Address{
			City:   "Ставрополь",
			Street: "Кулакова",
			House:  "2",
		},
		Products: []Product{product},
		RegistrationDate: time.Date(
			2026, 12, 12, 12, 12, 0, 0, time.UTC,
		),
	}

	t.Run("сериализация пользователя", func(t *testing.T) {
		data := ToMap(user)

		if data["Name"] != "Артур" {
			t.Errorf("ожидалось имя Артур, получено %v", data["Name"])
		}
	})

	t.Run("восстановление пользователя", func(t *testing.T) {
		data := ToMap(user)
		var restored User

		if err := FromMap(data, &restored); err != nil {
			t.Fatalf("ошибка восстановления: %v", err)
		}

		if restored.Name != user.Name {
			t.Errorf("ожидалось %s, получено %s",
				user.Name, restored.Name)
		}
	})

	t.Run("создание товара фабрикой", func(t *testing.T) {
		object, err := Create("Product")
		if err != nil {
			t.Fatalf("ошибка создания: %v", err)
		}

		if _, ok := object.(*Product); !ok {
			t.Errorf("ожидался *Product, получен %T", object)
		}
	})

	t.Run("создание пользователя фабрикой", func(t *testing.T) {
		object, err := Create("User")
		if err != nil {
			t.Fatalf("ошибка создания: %v", err)
		}

		if _, ok := object.(*User); !ok {
			t.Errorf("ожидался *User, получен %T", object)
		}
	})

	t.Run("неизвестный тип фабрики", func(t *testing.T) {
		_, err := Create("Unknown")
		if err == nil {
			t.Error("ожидалась ошибка для неизвестного типа")
		}
	})
}
