package main

import (
	"fmt"
	"reflect"
)

type User struct {
	FirstName string `transform:"uppercase"`
}

func main() {
	user := User{FirstName: "pouya"}

	field, _ := reflect.TypeOf(user).FieldByName("FirstName")

	transform := field.Tag.Get("transform")

	fmt.Println(transform) // uppercase
}
