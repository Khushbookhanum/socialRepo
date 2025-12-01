package model

import (
	"database/sql"
	"time"
)

type Otp struct {
	ID        int            `db:"id"`
	UUID      sql.NullString `db:"uuid"`
	Otp       string         `db:"otp"`
	SentTo    string         `db:"sent_to"`
	SentOn    string         `db:"sent_on"`
	OtpFor    string         `db:"otp_for"`
	IsUsed    string         `db:"is_used"`
	ExpiresOn time.Time      `db:"expires_on"`
	CreatedAt time.Time      `db:"created_at"`
	UpdatedAt sql.NullTime   `db:"updated_at"`
	DeletedAt sql.NullTime   `db:"deleted_at"`
}

var OtpModelMap = map[string]FieldStruct{
	"ID":        {MySQLDatatype: "int", FieldName: "id"},
	"UUID":      {MySQLDatatype: "char", FieldName: "uuid"},
	"Otp":       {MySQLDatatype: "varchar", FieldName: "otp"},
	"SentTo":    {MySQLDatatype: "enum", FieldName: "sent_to"},
	"SentOn":    {MySQLDatatype: "varchar", FieldName: "sent_on"},
	"OtpFor":    {MySQLDatatype: "varchar", FieldName: "otp_for"},
	"IsUsed":    {MySQLDatatype: "enum", FieldName: "is_used"},
	"ExpiresOn": {MySQLDatatype: "datetime", FieldName: "expires_on"},
	"CreatedAt": {MySQLDatatype: "datetime", FieldName: "created_at"},
	"UpdatedAt": {MySQLDatatype: "datetime", FieldName: "updated_at"},
	"DeletedAt": {MySQLDatatype: "datetime", FieldName: "deleted_at"},
}
