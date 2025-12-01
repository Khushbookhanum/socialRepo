package model

import (
	"database/sql"
	"time"
)

type Follower struct {
	ID         int          `db:"id"`
	UserID     int          `db:"user_id"`
	FollowerID int          `db:"follower_id"`
	CreatedAt  time.Time    `db:"created_at"`
	UpdatedAt  sql.NullTime `db:"updated_at"`
	DeletedAt  sql.NullTime `db:"deleted_at"`
}

var FollowerModelMap = map[string]FieldStruct{
	"ID":         {MySQLDatatype: "int", FieldName: "id"},
	"UserID":     {MySQLDatatype: "int", FieldName: "user_id"},
	"FollowerID": {MySQLDatatype: "int", FieldName: "follower_id"},
	"CreatedAt":  {MySQLDatatype: "datetime", FieldName: "created_at"},
	"UpdatedAt":  {MySQLDatatype: "datetime", FieldName: "updated_at"},
	"DeletedAt":  {MySQLDatatype: "datetime", FieldName: "deleted_at"},
}
