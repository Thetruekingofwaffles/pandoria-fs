package chunking_test

import (
	"os"
	"testing"

	"github.com/Thetruekingofwaffles/pandoria/cmd/chunking"
	"github.com/stretchr/testify"
	"github.com/stretchr/testify/assert"
	//"errors"
)





//Make it an official testing function eventually
func Test_chunking_concat(t *testing.T) {
	var filename string = "cmd/test_assets/Karl_Marx.jpg"

	file, err := os.ReadFile(filename)
	if err != nil {

		//panic("Paniced for aforementioned reason")
		//ultimate = errors.New("File couldn't be read")
		panic("File coudln't be read")
	} else {
		x := chunking.Mib_chunker(file)
		y := chunking.Mib_concat(x)

		for byte := range file {
			var og_file uint8 = file[byte]
			var new_file uint8 = y[byte]

			if og_file != new_file {
				panic("The file's aren't equivalnent\nMake this a test later")
			}
			//fmt.Println(og_file)
			//fmt.Println(new_file)
		}
		err := os.WriteFile("cmd/test_assets/new_Karl_marx.jpg", y, 0644)
		if err != nil {
			panic("Failed to write file")
		}
		//fmt.Println("It worked")
	}
	
}