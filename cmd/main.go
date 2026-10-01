package main

// Incorperate git the scope has increased, clean up dead code
import (
	"fmt"
	"os"
	//"testing"
	//"github.com/stretchr/testify/assert"
	//"errors"
	"github.com/Thetruekingofwaffles/pandoria/cmd/chunking"
)



func main() {

	//placeholding text
	var filename string = "cmd/test_assets/Big Buck Bunny.mp4"
	file, err := os.ReadFile(filename)
	fmt.Println("It went")
	if err != nil {

		//panic("Paniced for aforementioned reason")
		//ultimate = errors.New("File couldn't be read")
		panic("File coudln't be read")
	}
	chunky := chunking.Mib_chunker(file)
	fmt.Println("Chunker")


	for i := range chunky {
		fmt.Println(chunky[i])
	}
	
	


	
	//chunking.Test_chunking_concat()
}

