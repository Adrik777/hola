package hola

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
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
	return "polla"
}

type Customer struct {
	Id        int       `hola:"id"`
	Name      string    `hola:"name"`
	Email     string    `hola:"email"`
	Age       int       `hola:"age"`
	CreatedAt time.Time `hola:"created_at"`
}

func (Customer) TableName() string {
	return "customers"
}

func customersMapper(r *sql.Rows) ([]Customer, error) {
	var customers []Customer
	for r.Next() {
		var customer Customer
		err := r.Scan(&customer.Id, &customer.Name, &customer.Email, &customer.Age, &customer.CreatedAt)
		if err != nil {
			return nil, err
		}
	}
	if err := r.Err(); err != nil {
		return nil, err
	}
	return customers, nil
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
	err = RegisterModel(Customer{})
	if err != nil {
		t.Error(err)
	}
}

var ctx = context.Background()

func compare() {

}

// id
// name
// email
// age
// created_at
func TestOperations(t *testing.T) {
	// firstData := []map[string]interface{}{
	// 	{"name": "fabian", "email": "fabian@test.com", "age": 23},
	// 	{"name": "sofia", "email": "sofia.92@test.com", "age": 32},
	// 	{"name": "andres", "email": "andres_cool@test.com", "age": 27},
	// 	{"name": "valeria", "email": "valeria_m@test.com", "age": 21},
	// 	{"name": "diego", "email": "dieguito@test.com", "age": 35},
	// }

	// res, err := Execute(Insert(Customer{}, firstData), ctx)
	// if err != nil {
	// 	t.Error(err)
	// }
	// rows, err := res.RowsAffected()
	// if err != nil {
	// 	t.Error(err)
	// }
	// if rows != int64(len(firstData)) {
	// 	t.Error("se tuvieron que insertar la misma cantidad de rows")
	// }

	// customers, err := Query(Select(Customer{}), ctx, customersMapper)
	// if err != nil {
	// 	t.Error(err)
	// }

	// for i := range customers {
	// 	customer := &customers[i]

	// 	typ := reflect.TypeOf(*customer)
	// 	val := reflect.ValueOf(*customer)

	// 	for j := 0; j < typ.NumField(); j++ {
	// 		tag := typ.Field(j).Tag.Get("hola")
	// 		beforeInsert, ok := firstData[i][tag]
	// 		if !ok {
	// 			continue
	// 		}
	// 		afterInsert := val.Field(j).Interface()
	// 		if beforeInsert != afterInsert {
	// 			t.Errorf("mismatch on field %s: before=%v, after=%v", typ.Field(j).Name, beforeInsert, afterInsert)
	// 		}
	// 	}
	// }
	err := RegisterDB(db.Instance())
	if err != nil {
		t.Error(err)
	}

	err = RegisterModel(Customer{})
	if err != nil {
		t.Error(err)
	}

	toUpdate := []map[string]interface{}{
		{"id": 4, "name": "pedro"},
		{"id": 5, "name": "piedra"},
	}

	_, err = Execute(Update(Customer{}, toUpdate), ctx)
	fmt.Println(err)
}
