package main

import (
	"reflect"
)

type Person interface {
	Hello() string
}

type Mexican struct {
	Name string `test:"uno"`
	Age  int    `test:"dos"`
}

func (Mexican) Hello() string {
	return "Buenas tardes"
}

func main() {
	Test(Mexican{})
}

func Test(p Person) {
	t := reflect.TypeOf(p)

	for i := 0; i < t.NumField(); i++ {
	}

}
