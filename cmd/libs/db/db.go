package db

import (
	"github.com/glebarez/sqlite"
	"errors"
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

// returns all the values needed to make FUSEFILES
// First String is filename, Second is CID, last is inode
// Will eventually add time
func (f file) BuildFilesystem() (string, string, uint) {

	return f.Filename, f.CID, f.ID
}

type FuseFile struct {
	Real_file string
	Filename  string
	Inode     int
	//all attributes should be the same
}

var db = DB_init()

// For use in initalization
func DB_init() *gorm.DB {
	db, og_error := gorm.Open(sqlite.Open("./pandoria.db"), &gorm.Config{})

	if og_error != nil {
		panic("Something went catostrophically wrong initalizing the database")
	}

	og_error = db.AutoMigrate(&file{})
	if og_error != nil {
		panic("Something went wrong migrating the database")
	}
	return db
}


// Returns err in case the file has a duplicate field and ID so the whole object won't be passed back
// Doesn't panic on errors anymore but more advanced handlig 
func Create_file(CID string, filename string, tag1 string, tag2 string, tag3 string) (uint, error) {

	File := file{
		CID:      CID,
		Filename: filename,
		Tag1:     tag1,
		Tag2:     tag2,
		Tag3:     tag3,
	}
	if res := db.Create(&File); res.Error != nil {
		return 0, errors.New("Duplicate?")
	}

	return File.ID, nil
}

// Queries all files in a method that allows the FUSE Mount to initialize
func Get_Files() []file {
	files := make([]file, 0)
	err := db.Find(&files)
	if err.Error != nil {
		panic(err.Error)
	}
	return files

}

func Rename_File(og_name string, new_name string) error {
	result := db.Where(&file{CID: og_name}).Or(&file{Filename: og_name}).Update("Filename", og_name)
	if result.Error != nil {
		return errors.New("Either the CID/Original Filename doesn't exist, or there was a conflict with two files being named the same.")
	}

	// Code for handling updating the FUSE Mount

	
	return nil
}

func Delete(kill_me uint) error {
	err := db.Delete(&file{}, kill_me)
	if err != nil {
		return errors.New("Failed to delete the file for some reason?")
	}
	return nil
}

