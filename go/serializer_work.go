package main

import (
	"fmt"
	"reflect"
	"time"
)

// ToMap преобразует структуру в map[string]any.
func ToMap(obj any) map[string]any {
	result := make(map[string]any)
	value := reflect.ValueOf(obj)

	if value.Kind() == reflect.Pointer {
		if value.IsNil() {
			return result
		}
		value = value.Elem()
	}

	if value.Kind() != reflect.Struct {
		return result
	}

	typ := value.Type()

	for i := 0; i < value.NumField(); i++ {
		fieldInfo := typ.Field(i)
		field := value.Field(i)

		if !fieldInfo.IsExported() {
			continue
		}

		result[fieldInfo.Name] = valueToData(field)
	}

	return result
}

// valueToData рекурсивно преобразует значения полей.
func valueToData(value reflect.Value) any {
	if value.Kind() == reflect.Interface || value.Kind() == reflect.Pointer {
		if value.IsNil() {
			return nil
		}
		value = value.Elem()
	}

	if value.Type() == reflect.TypeOf(time.Time{}) {
		return value.Interface()
	}

	switch value.Kind() {
	case reflect.Struct:
		return ToMap(value.Interface())

	case reflect.Slice, reflect.Array:
		items := make([]any, value.Len())

		for i := 0; i < value.Len(); i++ {
			items[i] = valueToData(value.Index(i))
		}

		return items

	default:
		return value.Interface()
	}
}

// FromMap восстанавливает структуру из карты.
func FromMap(data map[string]any, obj any) error {
	value := reflect.ValueOf(obj)

	if value.Kind() != reflect.Pointer || value.IsNil() {
		return fmt.Errorf("ожидался ненулевой указатель")
	}

	value = value.Elem()

	if value.Kind() != reflect.Struct {
		return fmt.Errorf("ожидалась структура")
	}

	return fillStruct(value, data)
}

// fillStruct заполняет поля структуры.
func fillStruct(value reflect.Value, data map[string]any) error {
	for key, item := range data {
		field := value.FieldByName(key)

		if !field.IsValid() || !field.CanSet() {
			continue
		}

		if err := setField(field, item); err != nil {
			return fmt.Errorf("поле %s: %w", key, err)
		}
	}

	return nil
}

// setField присваивает значение полю с учётом его типа.
func setField(field reflect.Value, data any) error {
	if data == nil {
		return nil
	}

	source := reflect.ValueOf(data)

	if source.Type().AssignableTo(field.Type()) {
		field.Set(source)
		return nil
	}

	if field.Kind() == reflect.Pointer {
		pointer := reflect.New(field.Type().Elem())

		if err := setField(pointer.Elem(), data); err != nil {
			return err
		}

		field.Set(pointer)
		return nil
	}

	if field.Kind() == reflect.Struct {
		values, ok := data.(map[string]any)
		if !ok {
			return fmt.Errorf("ожидалась карта для структуры")
		}

		return fillStruct(field, values)
	}

	if field.Kind() == reflect.Slice {
		values, ok := data.([]any)
		if !ok {
			return fmt.Errorf("ожидался список")
		}

		result := reflect.MakeSlice(field.Type(), len(values), len(values))

		for i, item := range values {
			if err := setField(result.Index(i), item); err != nil {
				return err
			}
		}

		field.Set(result)
		return nil
	}

	if source.Type().ConvertibleTo(field.Type()) {
		field.Set(source.Convert(field.Type()))
		return nil
	}

	return fmt.Errorf("несовместимые типы %s и %s",
		source.Type(), field.Type())
}
