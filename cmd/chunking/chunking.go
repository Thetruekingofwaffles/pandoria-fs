package chunking

import (
	"os"
	"fs"
	"bufio"
)

// Size of a Megabyte
const mib uint32 = 1048576

// Size of Blake3 256 hash encoded into Base64
// 44 Charscters all ASCII url valid
const hash_length uint8 = 44

// You want to set an upper file limit so you can do a different algorithm
// for large files later (Set it to a set amount of GB)
// Current Maximum is 8 GiB, but is literally sleeping for a full 16
const max_file_size uint64 = (1024 * 1024 * 1024) * 8 // + 8

// Change this when significant changes happen
const version string = "0.0.1"
const header_filename string = "header.json" 


// needs less padding and stuff
// Consider doing Json, it'll just be read normally and be treated normal
// You can use String if you're serializing it into a human readable format like JSON
type header struct {
	Filename string
	
	Version string
	
	Total_chunks uint64 // 8 bytes 0-7 <- unnecessary now, the max amount of chunks in this version will always be 8192

	// Size of final chunk
	Straggler_size uint64
	
	Merkleproofs string
}


// Chunk of an original file that's labeled
// Validate the hash against the bytes
// You will pad TF outta this bitch and make it constanr
type payload struct {
	// 0-7, no offset
	// The index meant to be sortable
	Index uint64 //The index, meant to be sortable

	// Hashes the bytes below, generated at the same time
	// 8 - 51
	Hash [hash_length]byte //always should have a length of 44

	// Always 1 MiB(1048576 bytes) or less, the final one will be the most inconsistent
	// 52 - 1048623
	Bytes [mib]byte // the payload to be concatenated 
	
}

// Open the file then stream it into segments of a buffer
func File_chunker(path string) error{
	file, err := os.Open("path")
	defer file.Close()
	
	if (err != nil) {
		return err
	}
	


	return err // will add more specific return when finished
}



