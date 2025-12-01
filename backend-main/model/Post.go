package model

import (
	"database/sql"
	"time"
)

type Post struct {
	ID            int            `db:"id"`
	UserID        int            `db:"user_id"`
	Caption       sql.NullString `db:"caption"`
	Location      sql.NullString `db:"location"`
	LikesCount    int            `db:"likes_count"`
	CommentsCount int            `db:"comments_count"`
	CreatedAt     time.Time      `db:"created_at"`
	UpdatedAt     sql.NullTime   `db:"updated_at"`
	DeletedAt     sql.NullTime   `db:"deleted_at"`
}

var PostModelMap = map[string]FieldStruct{
	"ID":            {MySQLDatatype: "int", FieldName: "id"},
	"UserID":        {MySQLDatatype: "int", FieldName: "user_id"},
	"Caption":       {MySQLDatatype: "varchar", FieldName: "caption"},
	"Location":      {MySQLDatatype: "varchar", FieldName: "location"},
	"LikesCount":    {MySQLDatatype: "int", FieldName: "likes_count"},
	"CommentsCount": {MySQLDatatype: "int", FieldName: "comments_count"},
	"CreatedAt":     {MySQLDatatype: "datetime", FieldName: "created_at"},
	"UpdatedAt":     {MySQLDatatype: "datetime", FieldName: "updated_at"},
	"DeletedAt":     {MySQLDatatype: "datetime", FieldName: "deleted_at"},
}
