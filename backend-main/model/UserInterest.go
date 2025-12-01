package model

import (
	"database/sql"
	"time"
)

type UserInterest struct {
	ID         int          `db:"id"`
	UserID     int          `db:"user_id"`
	InterestID int          `db:"interest_id"`
	CreatedAt  time.Time    `db:"created_at"`
	UpdatedAt  sql.NullTime `db:"updated_at"`
	DeletedAt  sql.NullTime `db:"deleted_at"`
}

var UserInterestModelMap = map[string]FieldStruct{
	"ID":         {MySQLDatatype: "int", FieldName: "id"},
	"UserID":     {MySQLDatatype: "int", FieldName: "user_id"},
	"InterestID": {MySQLDatatype: "int", FieldName: "interest_id"},
	"CreatedAt":  {MySQLDatatype: "datetime", FieldName: "created_at"},
	"UpdatedAt":  {MySQLDatatype: "datetime", FieldName: "updated_at"},
	"DeletedAt":  {MySQLDatatype: "datetime", FieldName: "deleted_at"},
}
