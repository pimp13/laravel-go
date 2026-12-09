package main

import (
	"fmt"
	"reflect"
	"strings"
)

type TransformFunc func(string) string

var transformers = map[string]TransformFunc{
	"uppercase": strings.ToUpper,
	"lowercase": strings.ToLower,
	"trim":      strings.TrimSpace,
}

func Transform(data any) error {
	v := reflect.ValueOf(data)

	if v.Kind() != reflect.Ptr || v.IsNil() {
		return fmt.Errorf("data must be a non-nil pointer")
	}

	v = v.Elem()

	if v.Kind() != reflect.Struct {
		return fmt.Errorf("data must be a pointer to struct")
	}

	t := v.Type()

	for i := 0; i < v.NumField(); i++ {
		field := v.Field(i)
		structField := t.Field(i)

		tag := structField.Tag.Get("transform")

		if tag == "" {
			continue
		}

		if field.Kind() != reflect.String || !field.CanSet() {
			continue
		}

		value := field.String()

		transforms := strings.Split(tag, ",")

		for _, name := range transforms {
			name = strings.TrimSpace(name)

			transformer, exists := transformers[name]
			if !exists {
				continue
			}

			value = transformer(value)
		}

		field.SetString(value)
	}

	return nil
}

type User struct {
	FirstName string `transform:"uppercase"`
	LastName  string `transform:"lowercase"`
	Email     string `transform:"lowercase,trim"`
}

func main() {
	user := User{
		FirstName: "pOuya",
		LastName:  "GHAZANFARY",
		Email:     "             TEST@GMAIL.COM            ",
	}

	if err := Transform(&user); err != nil {
		panic(err)
	}

	fmt.Printf("%+v\n", user)
}
