package model

import (
	"database/sql"
	"time"
)

type PostResizedMedia struct {
	ID              int          `db:"id"`
	PostID          int          `db:"post_id"`
	OriginalMediaID int          `db:"original_media_id"`
	Name            string       `db:"name"`
	WIDth           int          `db:"width"`
	Height          int          `db:"height"`
	MediaPath       string       `db:"media_path"`
	CreatedAt       time.Time    `db:"created_at"`
	UpdatedAt       sql.NullTime `db:"updated_at"`
	DeletedAt       sql.NullTime `db:"deleted_at"`
}

var PostResizedMediaModelMap = map[string]FieldStruct{
	"ID":              {MySQLDatatype: "int", FieldName: "id"},
	"PostID":          {MySQLDatatype: "int", FieldName: "post_id"},
	"OriginalMediaID": {MySQLDatatype: "int", FieldName: "original_media_id"},
	"Name":            {MySQLDatatype: "varchar", FieldName: "name"},
	"WIDth":           {MySQLDatatype: "int", FieldName: "width"},
	"Height":          {MySQLDatatype: "int", FieldName: "height"},
	"MediaPath":       {MySQLDatatype: "varchar", FieldName: "media_path"},
	"CreatedAt":       {MySQLDatatype: "datetime", FieldName: "created_at"},
	"UpdatedAt":       {MySQLDatatype: "datetime", FieldName: "updated_at"},
	"DeletedAt":       {MySQLDatatype: "datetime", FieldName: "deleted_at"},
}
