package model

import (
	"database/sql"
	"time"
)

type Interest struct {
	ID        int            `db:"id"`
	Name      string         `db:"name"`
	Emoji     sql.NullString `db:"emoji"`
	Sequence  int            `db:"sequence"`
	CreatedAt time.Time      `db:"created_at"`
	DeletedAt sql.NullTime   `db:"deleted_at"`
}

var InterestModelMap = map[string]FieldStruct{
	"ID":        {MySQLDatatype: "int", FieldName: "id"},
	"Name":      {MySQLDatatype: "varchar", FieldName: "name"},
	"Emoji":     {MySQLDatatype: "varchar", FieldName: "emoji"},
	"Sequence":  {MySQLDatatype: "int", FieldName: "sequence"},
	"CreatedAt": {MySQLDatatype: "datetime", FieldName: "created_at"},
	"DeletedAt": {MySQLDatatype: "datetime", FieldName: "deleted_at"},
}
