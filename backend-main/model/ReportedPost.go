package model

import (
	"database/sql"
	"time"
)

type ReportedPost struct {
	ID           int          `db:"id"`
	PostUserID   int          `db:"post_user_id"`
	PostID       int          `db:"post_id"`
	ReportedByID int          `db:"reported_by_id"`
	Reason       string       `db:"reason"`
	CreatedAt    time.Time    `db:"created_at"`
	DeletedAt    sql.NullTime `db:"deleted_at"`
}

var ReportedPostModelMap = map[string]FieldStruct{
	"ID":           {MySQLDatatype: "int", FieldName: "id"},
	"PostUserID":   {MySQLDatatype: "int", FieldName: "post_user_id"},
	"PostID":       {MySQLDatatype: "int", FieldName: "post_id"},
	"ReportedByID": {MySQLDatatype: "int", FieldName: "reported_by_id"},
	"Reason":       {MySQLDatatype: "varchar", FieldName: "reason"},
	"CreatedAt":    {MySQLDatatype: "datetime", FieldName: "created_at"},
	"DeletedAt":    {MySQLDatatype: "datetime", FieldName: "deleted_at"},
}
