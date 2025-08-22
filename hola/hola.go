package hola

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"reflect"
	"strconv"
	"strings"
	"sync"
	"time"
)

type HolaModel interface {
	TableName() string
}

var ErrorRegister error = errors.New("** hola register error **: ")
var ErrorInsert error = errors.New("** hola insert error **: ")
var ErrorUpdate error = errors.New("** hola update error **: ")
var ErrorDbNotInitialized error = errors.New("** hola error **: db was not initialized")

type TableType map[string]bool

func (h TableType) String() string {
	builder := new(strings.Builder)
	builder.WriteString(`[`)
	for val := range h {
		builder.WriteString(`"`)
		builder.WriteString(val)
		builder.WriteString(`"`)
		builder.WriteString(" ")
	}
	builder.WriteString(`]`)
	return builder.String()
}

var (
	holaDb     *sql.DB
	holaTables = make(map[string]TableType)
)

func RegisterDB(db *sql.DB) error {
	if db == nil {
		return ErrorDbNotInitialized
	}

	holaDb = db
	return nil
}

func getColumnNamesFromDb(tableName string) (TableType, error) {
	if holaDb == nil {
		return nil, ErrorDbNotInitialized
	}
	rows, err := holaDb.Query(`
						SELECT column_name
						FROM information_schema.columns
						WHERE table_name = $1
	`, tableName)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var result = make(TableType)
	for rows.Next() {
		var columnName string
		err := rows.Scan(&columnName)
		if err != nil {
			return nil, err
		}
		result[columnName] = true
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	if len(result) == 0 {
		return nil, fmt.Errorf("%w table name %s, does not exists in database", ErrorRegister, tableName)
	}

	return result, nil
}

func RegisterModel(tables ...HolaModel) error { //Check on sql if everything is correct
	for _, table := range tables {
		t := reflect.TypeOf(table)
		tableName := table.TableName()

		if len(tableName) == 0 {
			return fmt.Errorf(`%w table name should not be empty %s`, ErrorRegister, t.Name())
		}
		if t.NumField() == 0 {
			return fmt.Errorf(`%w model %s cant have 0 atributes`, ErrorRegister, t.Name())
		}
		if _, ok := holaTables[tableName]; ok {
			for i := range t.NumField() {
				val, ok := t.Field(i).Tag.Lookup("hola")
				if !ok {
					continue
				}
				if _, ok = holaTables[tableName][val]; !ok {
					return fmt.Errorf(`%w column name %s not found in table %s %v`, ErrorRegister, val, t.Name(), holaTables[tableName])
				}
			}

			return fmt.Errorf(`%w table name is repeted %s`, ErrorRegister, tableName)
		}

		holaTables[tableName] = make(map[string]bool)
		dbColums, err := getColumnNamesFromDb(tableName)
		if err != nil {
			return err
		}
		for i := range t.NumField() {
			field := t.Field(i)
			val, ok := field.Tag.Lookup("hola")
			if !ok {
				return fmt.Errorf(`%w "hola" tag not initialized %s.%s`, ErrorRegister, t.Name(), field.Name)
			}
			if _, ok := dbColums[val]; !ok {

				return fmt.Errorf(`%w %s.%s hola:"%s" does not exists in real db columns: %v`, ErrorRegister, t.Name(), field.Name, val, dbColums)
			}
			holaTables[tableName][val] = true
		}
		var missing []string
		for val := range holaTables[tableName] {
			if _, ok := dbColums[val]; !ok {
				missing = append(missing, val)
			}
		}
		if len(missing) > 0 {
			return fmt.Errorf("%w model has missing attributes %v", ErrorRegister, missing)
		}
	}

	return nil
}

var QueryPool = sync.Pool{
	New: func() any {
		return &HolaQueryBuilder{
			Builder: strings.Builder{},
			Args:    []interface{}{},
		}
	},
}

type HolaQueryBuilder struct {
	Builder strings.Builder
	Args    []interface{}
	Error   error
}

func resetHolaQuery(h *HolaQueryBuilder) {
	h.Builder.Reset()
	h.Args = h.Args[:0]
	h.Error = nil

	QueryPool.Put(h)
}

func getOrderOfColumns(table HolaModel, valuesColums map[string]interface{}) ([]string, error) {
	tableName := table.TableName()
	cols, ok := holaTables[tableName]
	if !ok {
		return nil, fmt.Errorf("%w table name not found, perhaps you forgot to register %s", ErrorRegister, reflect.TypeOf(table).Name())
	}

	var result []string
	for key := range valuesColums {
		if _, ok := cols[key]; !ok {

			return nil, fmt.Errorf("%w column name %s does not exist in %v", ErrorRegister, key, holaTables[tableName])
		}
		if key != "id" {
			result = append(result, key)
		}
	}

	return result, nil
}

// ** QUERIES ** //
func Insert(table HolaModel, valuesToInsert []map[string]interface{}) *HolaQueryBuilder { //<- Array of interface?
	hola := QueryPool.Get().(*HolaQueryBuilder)
	if len(valuesToInsert) == 0 {
		err := fmt.Errorf("%w empty values", ErrorInsert)
		hola.Error = err
		return hola
	}
	colums, err := getOrderOfColumns(table, valuesToInsert[0])
	if err != nil {
		hola.Error = err
		return hola
	}

	hola.Builder.WriteString(`INSERT INTO `)
	hola.Builder.WriteString(table.TableName())

	for i, val := range colums {
		if i == 0 {
			hola.Builder.WriteString("(")
		}
		if i > 0 {
			hola.Builder.WriteString(",")
		}
		hola.Builder.WriteString(val)
		if i == len(colums)-1 {
			hola.Builder.WriteString(")")
		}
	}

	hola.Builder.WriteString(" VALUES ")

	i := 1
	var args []interface{}
	for h, val := range valuesToInsert {
		if h > 0 {
			hola.Builder.WriteString(",")
		}
		for j, col := range colums {
			if j == 0 {
				hola.Builder.WriteString("(")
			}
			if j > 0 {
				hola.Builder.WriteString(",")
			}
			hola.Builder.WriteString("$")
			hola.Builder.WriteString(strconv.Itoa(i))
			i += 1
			args = append(args, val[col])
			if j == len(colums)-1 {
				hola.Builder.WriteString(")")
			}
		}
	}
	hola.Args = args
	return hola
}

func Select(table HolaModel) *HolaQueryBuilder {
	hola := QueryPool.Get().(*HolaQueryBuilder)
	hola.Builder.WriteString("SELECT * FROM ")
	hola.Builder.WriteString(table.TableName())
	return hola
}

func (h *HolaQueryBuilder) Add(clasue string, args ...interface{}) *HolaQueryBuilder {
	h.Builder.WriteString(" ")
	h.Builder.WriteString(clasue)

	h.Args = append(h.Args, args...)
	return h
}

func Update(table HolaModel, valuesToUpdate []map[string]interface{}) *HolaQueryBuilder {
	hola := QueryPool.Get().(*HolaQueryBuilder)
	if len(valuesToUpdate) == 0 {
		err := fmt.Errorf("%w empty values", ErrorUpdate)
		hola.Error = err
		return hola
	}
	orderOfColums, err := getOrderOfColumns(table, valuesToUpdate[0])
	if err != nil {
		hola.Error = err
		return hola
	}
	hola.Builder.WriteString("UPDATE ")
	hola.Builder.WriteString(table.TableName())
	hola.Builder.WriteString(" SET ")

	var args []interface{}
	var argIndexIds []int
	var seenIdToUpdate = make(map[interface{}]int)
	var argIndex int = 0
	for i, val := range orderOfColums {
		if i > 0 {
			hola.Builder.WriteString(", ")
		}
		hola.Builder.WriteString(val)
		hola.Builder.WriteString(" = CASE id ")
		for j := range valuesToUpdate {
			arg, ok := valuesToUpdate[j][val]
			if !ok {
				continue
			}
			idToUpdate, ok := valuesToUpdate[j]["id"]
			if !ok {
				err := fmt.Errorf("%w MISSING ID, %v[%d]", ErrorUpdate, valuesToUpdate[j], j)
				hola.Error = err
				return hola
			}
			hola.Builder.WriteString("WHEN $")
			idPlaceHolder, ok := seenIdToUpdate[idToUpdate]
			if !ok {
				argIndex++
				seenIdToUpdate[idToUpdate] = argIndex
				hola.Builder.WriteString(strconv.Itoa(argIndex))

				argIndexIds = append(argIndexIds, argIndex)
				args = append(args, idToUpdate)
			} else {
				hola.Builder.WriteString(strconv.Itoa(idPlaceHolder))
			}
			argIndex++
			hola.Builder.WriteString(" THEN $")
			hola.Builder.WriteString(strconv.Itoa(argIndex))
			hola.Builder.WriteString(" ")

			args = append(args, arg)
		}
		hola.Builder.WriteString("END")
	}
	hola.Builder.WriteString(" WHERE id IN (")
	for i, v := range argIndexIds {
		if i > 0 {
			hola.Builder.WriteString(",")
		}
		hola.Builder.WriteString("$")
		hola.Builder.WriteString(strconv.Itoa(v))
	}
	hola.Builder.WriteString(")")
	hola.Args = args
	return hola
}

// ** DB Interaction ** //
func Execute(ctx context.Context, h *HolaQueryBuilder) (sql.Result, error) {
	defer resetHolaQuery(h)
	if h.Error != nil {
		return nil, h.Error
	}
	if holaDb == nil {
		return nil, ErrorDbNotInitialized
	}
	ctx, cancelfunc := context.WithTimeout(ctx, 5*time.Second)
	defer cancelfunc()
	return holaDb.ExecContext(ctx, h.Builder.String(), h.Args...)
}

func Query[T any](ctx context.Context, h *HolaQueryBuilder, mapper func(*sql.Rows) ([]T, error)) ([]T, error) {
	defer resetHolaQuery(h)
	if h.Error != nil {
		return nil, h.Error
	}
	if holaDb == nil {
		return nil, ErrorDbNotInitialized
	}
	ctx, cancelfunc := context.WithTimeout(ctx, 5*time.Second)
	defer cancelfunc()

	row, err := holaDb.QueryContext(ctx, h.Builder.String(), h.Args...)
	if err != nil {
		return nil, err
	}
	defer row.Close()

	return mapper(row)
}
