package db

import (
	"github.com/glebarez/sqlite"

	"gorm.io/gorm"
)

type file struct {
	gorm.Model
	CID      string `gorm:"UniqueIndex:idx_cid"`
	Filename string `gorm:"UniqueIndex:idx_filename"`
	Tag1     string
	Tag2     string
	Tag3     string
}


type FuseFile struct{
	Real_file string
	Filename string
	Inode int
	//all attributes should be the same
}

var db, og_error = gorm.Open(sqlite.Open("./pandoria.db"), &gorm.Config{})

// For use in initalization
func DB_init() *gorm.DB {
	if og_error != nil {
		panic("Something went catostrophically wrong initalizing the database")
	}

	og_error = db.AutoMigrate(&file{})
	if og_error != nil {
		panic("Something went wrong migrating the database")
	}
	return db
}

func Create_file(CID string, filename string, inode int, tag1 string, tag2 string, tag3 string) file {

	File := file{
		CID:      CID,
		Filename: filename,
		Tag1:     tag1,
		Tag2:     tag2,
		Tag3:     tag3,
	}
	if res := db.Create(&File); res.Error != nil {
		panic(res.Error)
	}
	return File

}


