package db

import (
	"github.com/glebarez/sqlite"
	
	"gorm.io/gorm"
)

type Files struct {
	gorm.Model
	CID      string	`gorm:"UniqueIndex:idx_cid"`
	filename string `gorm:"UniqueIndex:idx_filename"`
	inode    int
	tag1     string
	tag2     string
	tag3     string
}

var db, err = gorm.Open(sqlite.Open("pandoria.db"), &gorm.Config{})
func new_db() (*gorm.DB, error){
	db.AutoMigrate(&Files{})
	return db, err
}



func create_file(CID string, filename string, inode int, tag1 string, tag2 string, tag3 string) Files {
	File := Files{CID, filename, inode, tag1, tag2, tag3}
	if res := db.Create(&File); res.Error == nil {
		panic(res.Error)
	}
	return File 
}