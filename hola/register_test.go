package hola

import (
	"errors"
	"reflect"
	"testing"
)

type PersonErr struct {
	Age int
}

func (PersonErr) TableName() string {
	return ""
}

type Person struct {
	Name string `hola:"name"`
	Age  int    `hola:"age"`
}

func (Person) TableName() string {
	return "personas"
}

type Dog struct {
	Name string `hola:"dog_name"`
	Age  int    `hola:"dog_age"`
}

func (Dog) TableName() string {
	return "dogs"
}

func TestHola(t *testing.T) {
	err := Register(PersonErr{})
	if !errors.Is(err, ErrorRegister) {
		t.Errorf("Wrong error expected: %s, got: %s", ErrorRegister, err)
	}

	err = Register(Person{}, Dog{})
	if err != nil {
		t.Error(err)
	}
	expected := map[string]map[string]bool{
		"personas": {"name": true, "age": true},
		"dogs":     {"dog_name": true, "dog_age": true},
	}
	if !reflect.DeepEqual(Tables, expected) {
		t.Error("Tables and expected should be equals")
	}
}
