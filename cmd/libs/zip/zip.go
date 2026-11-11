package zip

/* 
import (
	"archive/zip"
	"github.com/klauspost/compress/zstd"
	//"bytes"
	"errors"
	"io"
	fs "io/fs"
	"os"

	//header "github.com/Thetruekingofwaffles/pandoria/cmd/libs/chunking"
	
)
*/

/* 
// Filename is what's stored inside
// You access different functions to get returns out Zip
// For example if Header is requested it gets the header out the Zip WriteFile
// If a number is requested it gets the number
type WriteFile struct {
	filename string
}
func (e *WriteFile) ReadChunk() {
	
}

// Unzips and reads files
// Contains the Zip
// Header data for handling
// Filename as well
// At the time of creation, it implicitly assumes the file wasn't tampered with in storage post download
type ReadFile struct {
	zip *zip.ReadCloser
	header header.Header
	name string
}

func(r ReadFile) Read(size)


func (rf *ReadFile) Close() {
 	rf.zip.Close()
 }
*/


// You should submit a Filename that includes both the Roothash and Merkle Proof
// returns an error

/* 
// Low level file decompressor and reader
func decompress_file(PF string, query) ([]byte, error){	
	decomp := zstd.ZipDecompressor()
	zip_reader, zip_err := zip.OpenReader(PF)
	if zip_err != nil {
		return make([]byte, 32), errors.New("Failed to create Zip Reader")
	}
	zip_reader.RegisterDecompressor(zstd.ZipMethodWinZip, decomp)
	files := zip_reader.File[]
}
*/
