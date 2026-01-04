package interfaces

import "database/sql"

type IDatabase interface {
	Exec(string, ...interface{}) (sql.Result, error)
	Query(query string, args ...interface{}) (*sql.Rows, error)
}
