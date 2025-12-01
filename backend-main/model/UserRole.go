package model

import (
	"database/sql"
	"time"
)

type UserRole struct {
	ID        int          `db:"id"`
	UserID    int          `db:"user_id"`
	RoleID    int          `db:"role_id"`
	CreatedAt time.Time    `db:"created_at"`
	DeletedAt sql.NullTime `db:"deleted_at"`
}

var UserRoleModelMap = map[string]FieldStruct{
	"ID":        {MySQLDatatype: "int", FieldName: "id"},
	"UserID":    {MySQLDatatype: "int", FieldName: "user_id"},
	"RoleID":    {MySQLDatatype: "int", FieldName: "role_id"},
	"CreatedAt": {MySQLDatatype: "datetime", FieldName: "created_at"},
	"DeletedAt": {MySQLDatatype: "datetime", FieldName: "deleted_at"},
}
