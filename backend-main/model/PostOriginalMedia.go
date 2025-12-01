package model

import (
	"database/sql"
	"time"
)

type PostOriginalMedia struct {
	ID        int            `db:"id"`
	UUID      sql.NullString `db:"uuid"`
	PostID    int            `db:"post_id"`
	MediaType sql.NullString `db:"media_type"`
	Name      string         `db:"name"`
	Sequence  int            `db:"sequence"`
	MediaPath string         `db:"media_path"`
	CreatedAt time.Time      `db:"created_at"`
	UpdatedAt sql.NullTime   `db:"updated_at"`
	DeletedAt sql.NullTime   `db:"deleted_at"`
}

var PostOriginalMediaModelMap = map[string]FieldStruct{
	"ID":        {MySQLDatatype: "int", FieldName: "id"},
	"UUID":      {MySQLDatatype: "char", FieldName: "uuid"},
	"PostID":    {MySQLDatatype: "int", FieldName: "post_id"},
	"MediaType": {MySQLDatatype: "enum", FieldName: "media_type"},
	"Name":      {MySQLDatatype: "varchar", FieldName: "name"},
	"Sequence":  {MySQLDatatype: "int", FieldName: "sequence"},
	"MediaPath": {MySQLDatatype: "varchar", FieldName: "media_path"},
	"CreatedAt": {MySQLDatatype: "datetime", FieldName: "created_at"},
	"UpdatedAt": {MySQLDatatype: "datetime", FieldName: "updated_at"},
	"DeletedAt": {MySQLDatatype: "datetime", FieldName: "deleted_at"},
}
