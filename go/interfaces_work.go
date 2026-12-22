package main

import "fmt"

// Serializable определяет интерфейс сериализуемых объектов.
type Serializable interface {
	ToMap() map[string]any
}

// ToMap реализует интерфейс Serializable для Product.
func (p Product) ToMap() map[string]any {
	return ToMap(p)
}

// describe определяет тип переданного объекта.
func describe(x any) string {
	switch value := x.(type) {
	case Product:
		return fmt.Sprintf(
			"Товар: %s, цена: %.2f, количество: %d",
			value.Name,
			value.Price,
			value.Quantity,
		)

	case Address:
		return fmt.Sprintf(
			"Адрес: %s, улица %s, дом %s",
			value.City,
			value.Street,
			value.House,
		)

	case User:
		return fmt.Sprintf(
			"Пользователь: %s, возраст: %d",
			value.Name,
			value.Age,
		)

	case Serializable:
		return fmt.Sprintf("Сериализуемый объект: %v", value.ToMap())

	default:
		return fmt.Sprintf("Неизвестный тип: %T", x)
	}
}
