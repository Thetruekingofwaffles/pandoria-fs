package chunking

import (
	// "fmt"
	// "os"
	// "testing"
	// "github.com/stretchr/testify/assert"
	// "errors"
	"github.com/cbergoon/merkletree"
	"lukechampine.com/blake3"
)

type DistributedFile struct {
	//tree Record
	bytes  [][]byte
	slices uint
}

type Content interface {
	CalculateHash() ([][]byte, error)
}

//A collection of all the individual payloads
//They are ordered, you will make a method to
// order them based on index
type Chunk struct {
	//digest64 string
	payload []payload
}

//Use the index on the payloads to sort them
//Useful for reassembling a file from fragments
func (e Chunk) sort() {
	//var sort_map [payload]int = 
}


func (e Chunk) returnPayload() []payload {
	return e.payload
}



//Chunk of an original file that's labeled
type payload struct {
	index int //The index, meant to be sortable
	bytes []byte //the payload to be concatenated
}
func (e payload) byte() []byte {
	return e.bytes
}





// add an error state as well
// consider making it a byte based method to parallel the concat
// Chunks the bytes into payload structs
func Mib_chunker(file []byte) []payload {
	//var ultimate error

	var filelength int = len(file)
	var pre_chunks int = filelength/1048576 - 1 // -1 for 0 based indexing
	var initial_alloc = filelength / 1048576
	
	var chunks []payload = make([]payload, initial_alloc, initial_alloc + 1)

	
	for i := range pre_chunks {
		var mib_end int = (i+1)*1048576 - 1
		var mib_start int = i * 1048576

		
		chunks = append(chunks, payload{i, file[mib_start:mib_end]})
	}

	var remainder int = filelength - pre_chunks
	if remainder != 0 {
		strangler := len(chunks) * 1048576 //- 1 //for 0 indexing or not since you want one over actually
		var index int = len(chunks) + 1 //literally just for stuct
		
		chunks = append(chunks, payload{index, file[strangler:filelength]})
	}
	return chunks
}

//iterate over the payloads
// You will need more checks and error varients here
func Mib_concat(chunks Chunk) []byte {
	
	var payloads []payload = chunks.returnPayload() 
	var return_me []byte = make([]byte, len(payloads))
	
	//loops over the array of slices and the bytes inside
	for i := range payloads {
	//bytes := chunks.payload[i].bytes
	var append_me []byte = payloads[i].byte() 

	
	return_me = append(return_me, append_me...)
	}
	return return_me

}

func hash_slice([][]byte) {
	
}
