package model

import (
	"database/sql"
	"time"
)

type User struct {
	ID          int            `db:"id"`
	Email       string         `db:"email"`
	Name        sql.NullString `db:"name"`
	Username    string         `db:"username"`
	Mobile      sql.NullString `db:"mobile"`
	Gender      sql.NullString `db:"gender"`
	Dob         sql.NullString `db:"dob"`
	Bio         sql.NullString `db:"bio"`
	Website     sql.NullString `db:"website"`
	AccountType sql.NullString `db:"account_type"`
	IsVerified  sql.NullString `db:"is_verified"`
	Status      sql.NullString `db:"status"`
	CreatedAt   time.Time      `db:"created_at"`
	UpdatedAt   sql.NullTime   `db:"updated_at"`
	DeletedAt   sql.NullTime   `db:"deleted_at"`
}

var UserModelMap = map[string]FieldStruct{
	"ID":          {MySQLDatatype: "int", FieldName: "id"},
	"Email":       {MySQLDatatype: "varchar", FieldName: "email"},
	"Name":        {MySQLDatatype: "varchar", FieldName: "name"},
	"Username":    {MySQLDatatype: "varchar", FieldName: "username"},
	"Mobile":      {MySQLDatatype: "varchar", FieldName: "mobile"},
	"Gender":      {MySQLDatatype: "enum", FieldName: "gender"},
	"Dob":         {MySQLDatatype: "date", FieldName: "dob"},
	"Bio":         {MySQLDatatype: "varchar", FieldName: "bio"},
	"Website":     {MySQLDatatype: "varchar", FieldName: "website"},
	"AccountType": {MySQLDatatype: "enum", FieldName: "account_type"},
	"IsVerified":  {MySQLDatatype: "enum", FieldName: "is_verified"},
	"Status":      {MySQLDatatype: "enum", FieldName: "status"},
	"CreatedAt":   {MySQLDatatype: "datetime", FieldName: "created_at"},
	"UpdatedAt":   {MySQLDatatype: "datetime", FieldName: "updated_at"},
	"DeletedAt":   {MySQLDatatype: "datetime", FieldName: "deleted_at"},
}
