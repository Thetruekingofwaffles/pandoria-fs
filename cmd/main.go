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
	var filename string = "go_tutorials/tutorial_2/cmd/Karl_Marx.jpg"

	mib_chunker(filename)

	fmt.Println("It worked")
	
}

func test_algorithm() {
	var elements []int = []int{0, 1, 2, 3, 4, 5, 6, 7, 8}
	lenn := len(elements)
	if len(elements)%2 != 0 {
		elements = append(elements, lenn)
	}
}

//add an error state as well
func mib_chunker(path string) ([][]uint8, error) {
	//var ultimate error
	
	file, err := os.ReadFile(path)
	if err != nil {
		//fmt.Println("File coudln't be read")
		//panic("Paniced for aforementioned reason")
		//ultimate = errors.New("File couldn't be read")
		return [][]uint8{}, err
	}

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
	return chunks, err
}

func mib_concat(chunks [][]uint8) []uint8 {
	return_me := []uint8{}
	for i, v := range chunks {
		for ii := range v {
			return_me = append(return_me, chunks[i][ii])
		}
	//return_me = append(return_me, [i]chunks[])
	}
	return return_me
	
}
