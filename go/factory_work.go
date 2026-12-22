package main

import (
	"fmt"
	"reflect"
)

// typeRegistry хранит доступные типы объектов.
var typeRegistry = map[string]reflect.Type{
	"Product": reflect.TypeOf(Product{}),
	"Address": reflect.TypeOf(Address{}),
	"User":    reflect.TypeOf(User{}),
}

// Create создаёт новый объект по имени типа.
func Create(typeName string) (any, error) {
	objectType, exists := typeRegistry[typeName]

	if !exists {
		return nil, fmt.Errorf(
			"тип %s не зарегистрирован",
			typeName,
		)
	}

	return reflect.New(objectType).Interface(), nil
}
