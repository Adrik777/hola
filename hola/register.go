package hola

import (
	"errors"
	"fmt"
	"reflect"
)

type HolaTable interface {
	TableName() string
}

var ErrorRegister error = errors.New("register error: ")

var Tables = make(map[string]map[string]bool)

func Register(tables ...HolaTable) error {
	for _, table := range tables {
		t := reflect.TypeOf(table)
		tableName := table.TableName()

		if len(tableName) == 0 {
			return fmt.Errorf(`%w table name should not be empty %s`, ErrorRegister, t.Name())
		}
		if _, ok := Tables[tableName]; ok {
			return fmt.Errorf(`%w table name is repeted %s`, ErrorRegister, tableName)
		}

		Tables[tableName] = make(map[string]bool)

		for i := range t.NumField() {
			field := t.Field(i)
			val, ok := field.Tag.Lookup("hola")
			if !ok {
				return fmt.Errorf(`%w "hola" tag not initialized %s.%s`, ErrorRegister, t.Name(), field.Name)
			}
			Tables[tableName][val] = true
		}
	}

	return nil
}
