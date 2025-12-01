package model

import (
	"database/sql"
	"time"
)

type PostComment struct {
	ID            int           `db:"id"`
	PostID        int           `db:"post_id"`
	UserID        int           `db:"user_id"`
	PostCommentID sql.NullInt64 `db:"post_comment_id"`
	Comment       string        `db:"comment"`
	Status        string        `db:"status"`
	CreatedAt     time.Time     `db:"created_at"`
	UpdatedAt     sql.NullTime  `db:"updated_at"`
	DeletedAt     sql.NullTime  `db:"deleted_at"`
}

var PostCommentModelMap = map[string]FieldStruct{
	"ID":            {MySQLDatatype: "int", FieldName: "id"},
	"PostID":        {MySQLDatatype: "int", FieldName: "post_id"},
	"UserID":        {MySQLDatatype: "int", FieldName: "user_id"},
	"PostCommentID": {MySQLDatatype: "int", FieldName: "post_comment_id"},
	"Comment":       {MySQLDatatype: "varchar", FieldName: "comment"},
	"Status":        {MySQLDatatype: "enum", FieldName: "status"},
	"CreatedAt":     {MySQLDatatype: "datetime", FieldName: "created_at"},
	"UpdatedAt":     {MySQLDatatype: "datetime", FieldName: "updated_at"},
	"DeletedAt":     {MySQLDatatype: "datetime", FieldName: "deleted_at"},
}
