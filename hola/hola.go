package hola

import (
	"database/sql"
	"errors"
	"fmt"
	"reflect"
	"strconv"
	"strings"
	"sync"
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
	holaTables = make(map[string]TableType)
)

func getColumnNamesFromDb(db *sql.DB, tableName string) (TableType, error) {
	if db == nil {
		return nil, ErrorDbNotInitialized
	}
	rows, err := db.Query(`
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

func RegisterModel(db *sql.DB, tables ...HolaModel) error { //Check on sql if everything is correct
	if db == nil {
		return ErrorDbNotInitialized
	}
	for _, table := range tables {
		t := reflect.TypeOf(table)
		tableName := table.TableName()

		if len(tableName) == 0 {
			return fmt.Errorf(`%w table name should not be empty %s`, ErrorRegister, t.Name())
		}
		if t.NumField() == 0 {
			return fmt.Errorf(`%w model %s cant have 0 atributes`, ErrorRegister, t.Name())
		}
		if _, ok := holaTables[tableName]; ok { // esto causa problemas si se registra primero un DTO
			for i := range t.NumField() {
				val, ok := t.Field(i).Tag.Lookup("hola")
				if !ok {
					continue
				}
				if _, ok = holaTables[tableName][val]; !ok {
					return fmt.Errorf(`%w column "%s" not found in table "%s" %v`, ErrorRegister, val, tableName, holaTables[tableName])
				}
			}

			return fmt.Errorf(`%w table name is repeted %s`, ErrorRegister, tableName)
		}

		holaTables[tableName] = make(map[string]bool)
		dbColums, err := getColumnNamesFromDb(db, tableName)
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
		return &SQLSentence{
			Builder: strings.Builder{},
		}
	},
}

type SQLSentence struct {
	Builder strings.Builder
}

func resetHolaQuery(h *SQLSentence) {
	h.Builder.Reset()

	QueryPool.Put(h)
}

func getOrderOfColumns(table HolaModel, valuesColums map[string]interface{}, ommitId bool) ([]string, error) {
	tableName := table.TableName()
	cols, ok := holaTables[tableName]
	if !ok {
		return nil, fmt.Errorf("%w table name not found, perhaps you forgot to register %s", ErrorRegister, reflect.TypeOf(table).Name())
	}

	var result []string
	if _, ok := cols["id"]; ok && !ommitId {
		result = append(result, "id")
	}
	for key := range valuesColums {
		if _, ok := cols[key]; !ok {
			return nil, fmt.Errorf(`%w column "%s" does not exist in table "%s"%v`, ErrorRegister, key, tableName, holaTables[tableName])
		}
		if key == "id" {
			continue
		}
		result = append(result, key)
	}

	return result, nil
}

// ** QUERIES ** //
func Insert(table HolaModel, valuesToInsert []map[string]interface{}) (string, []interface{}, error) { //<- Array of interface?
	hola := QueryPool.Get().(*SQLSentence)
	defer resetHolaQuery(hola)
	if len(valuesToInsert) == 0 {
		err := fmt.Errorf("%w empty values", ErrorInsert)
		return "", nil, err
	}
	ommitId := true
	colums, err := getOrderOfColumns(table, valuesToInsert[0], ommitId)
	if err != nil {
		return "", nil, err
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
	return hola.Builder.String(), args, nil
}

func postgresCast(v interface{}) string {
	switch v.(type) {
	case int, int8, int16, int32, int64:
		return "::int"
	case uint, uint8, uint16, uint32, uint64:
		return "::int"
	case float32, float64:
		return "::float8"
	case string:
		return "::text"
	case bool:
		return "::boolean"
	default:
		return "::text" // por default tratamos como text
	}
}

func Update(table HolaModel, valuesToUpdate []map[string]interface{}) (string, []interface{}, error) {
	hola := QueryPool.Get().(*SQLSentence)
	defer resetHolaQuery(hola)
	if len(valuesToUpdate) == 0 {
		err := fmt.Errorf("%w empty values", ErrorUpdate)
		return "", nil, err
	}
	ommitId := false
	orderOfColums, err := getOrderOfColumns(table, valuesToUpdate[0], ommitId)
	if err != nil {
		return "", nil, err
	}
	hola.Builder.WriteString("UPDATE ")
	hola.Builder.WriteString(table.TableName())
	hola.Builder.WriteString(" AS a SET ")
	first := true
	for _, columnName := range orderOfColums {
		if columnName == "id" {
			continue
		}
		if !first {
			hola.Builder.WriteString(", ")
		}
		hola.Builder.WriteString(columnName)
		hola.Builder.WriteString(" = b.")
		hola.Builder.WriteString(columnName)
		first = false
	}
	hola.Builder.WriteString(" FROM (VALUES ")
	var args []interface{}
	var index int = 1
	for i, row := range valuesToUpdate {
		if i > 0 {
			hola.Builder.WriteString(", ")
		}
		hola.Builder.WriteString("(")
		for j, columnName := range orderOfColums {
			val, ok := row[columnName]
			if !ok {
				continue
			}
			if j > 0 {
				hola.Builder.WriteString(", ")
			}
			args = append(args, val)
			hola.Builder.WriteString("$")
			hola.Builder.WriteString(strconv.Itoa(index))
			hola.Builder.WriteString(postgresCast(val))
			index++
		}
		hola.Builder.WriteString(")")
	}
	hola.Builder.WriteString(") AS b(")
	for i, columnName := range orderOfColums {
		if i > 0 {
			hola.Builder.WriteString(", ")
		}
		hola.Builder.WriteString(columnName)
	}
	hola.Builder.WriteString(") WHERE a.id = b.id")
	return hola.Builder.String(), args, nil
}
