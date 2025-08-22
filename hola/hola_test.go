package hola

import (
	"errors"
	"testing"
	"time"

	"holadb.com/db"
)

type Test1 struct {
}

func (Test1) TableName() string {
	return "random"
}

type Test2 struct {
	Hola string `hola:"polla"`
}

func (Test2) TableName() string {
	return "customers"
}

type Customers struct {
	Id        int       `hola:"id"`
	Name      string    `hola:"name"`
	Email     string    `hola:"email"`
	Age       int       `hola:"age"`
	CreatedAt time.Time `hola:"created_at"`
}

func (Customers) TableName() string {
	return "customers"
}
func TestRegister(t *testing.T) {
	err := RegisterDB(db.Instance())
	if err != nil {
		t.Error(err)
	}
	err = RegisterModel(Test1{})
	if !errors.Is(err, ErrorRegister) {
		t.Error(err)
	}
	err = RegisterModel(Test2{})
	if !errors.Is(err, ErrorRegister) {
		t.Error(err)
	}
	err = RegisterModel(Customers{})

}
