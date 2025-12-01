package model

import (
	"database/sql"
	"time"
)

type PostLike struct {
	ID        int          `db:"id"`
	PostID    int          `db:"post_id"`
	UserID    int          `db:"user_id"`
	CreatedAt time.Time    `db:"created_at"`
	UpdatedAt sql.NullTime `db:"updated_at"`
	DeletedAt sql.NullTime `db:"deleted_at"`
}

var PostLikeModelMap = map[string]FieldStruct{
	"ID":        {MySQLDatatype: "int", FieldName: "id"},
	"PostID":    {MySQLDatatype: "int", FieldName: "post_id"},
	"UserID":    {MySQLDatatype: "int", FieldName: "user_id"},
	"CreatedAt": {MySQLDatatype: "datetime", FieldName: "created_at"},
	"UpdatedAt": {MySQLDatatype: "datetime", FieldName: "updated_at"},
	"DeletedAt": {MySQLDatatype: "datetime", FieldName: "deleted_at"},
}
