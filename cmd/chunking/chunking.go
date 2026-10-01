package chunking

//"fmt"
//"os"
//"testing"
//"github.com/stretchr/testify/assert"
//"errors"
//"github.com/cbergoon/merkletree"

type DistributedFile struct {
	//tree Record
	bytes  []byte
	slices uint
}

// add an error state as well
// consider making it a byte based method to parallel the concat
func Mib_chunker(file []byte) [][]byte {
	//var ultimate error

	var filelength int = len(file)
	var pre_chunks int = filelength/1048576 - 1 // -1 for 0 based indexing

	chunks := [][]byte{}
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

func Mib_concat(chunks [][]byte) []byte {
	return_me := []byte{}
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

func trees(bytes [][]byte) {

}
