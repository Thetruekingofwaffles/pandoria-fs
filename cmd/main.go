package main

// Incorperate git the scope has increased, clean up dead code
import (
	"fmt"
	"os"
	//"errors"
)

type DistributedFile struct {
	//tree placeholder
	bytes  []uint8
	slices uint
}

func main() {
	var filename string = "/home/thetruekingofwaffles/Documents/Your_Programs_Mason/go_programs/pandoria/cmd/Karl_Marx.jpg"

	file, err := os.ReadFile(filename)
	if err != nil {

		//panic("Paniced for aforementioned reason")
		//ultimate = errors.New("File couldn't be read")
		fmt.Println("File coudln't be read")
	} else {
		x := mib_chunker(file)
		y := mib_concat(x)

		for byte := range file {
			var og_file uint8 = file[byte]
			var new_file uint8 = y[byte]

			if og_file != new_file {
				panic("The file's aren't equivalnent\nMake this a test later")
			}
			fmt.Println(og_file)
			fmt.Println(new_file)
		}

		fmt.Println("It worked")
	}

}

func test_algorithm() {
	var elements []int = []int{0, 1, 2, 3, 4, 5, 6, 7, 8}
	lenn := len(elements)
	if len(elements)%2 != 0 {
		elements = append(elements, lenn)
	}
}

// add an error state as well
// consider making it a byte based method to parallel the concat
func mib_chunker(file []byte) [][]uint8 {
	//var ultimate error

	var filelength int = len(file)
	var pre_chunks int = filelength/1048576 - 1 // -1 for 0 based indexing

	chunks := [][]uint8{}
	for i := range pre_chunks {
		var mib_end int = (i+1)*1048576 - 1
		var mib_start int = i * 1048576

		chunks = append(chunks, file[mib_start:mib_end])
	}

	var remainder int = filelength - pre_chunks
	if remainder != 0 {
		strangler := len(chunks) * 1048576 //- 1 //for 0 indexing or not since you want one over actually
		chunks = append(chunks, file[strangler:filelength])
	}
	return chunks
}

func mib_concat(chunks [][]uint8) []uint8 {
	return_me := []uint8{}
	//loops over the array of slices and the bytes inside
	for i, slice := range chunks {
		//byte index
		for bytei := range slice {
			return_me = append(return_me, chunks[i][bytei])
		}
		//return_me = append(return_me, [i]chunks[])
	}
	return return_me

}
