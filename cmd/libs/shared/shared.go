package shared

import (
	"encoding/json/v2"
	"errors"
	"os"
	"path/filepath"
	"strings"
)

const mib uint32 = 1048576

// Try to stop the import cycle

// needs less padding and stuff
// Consider doing Json, it'll just be read normally and be treated normal
// You can use String if you're serializing it into a human readable format like JSON
type Header struct {
	Version string //`toml:"version" comment:"Don't edit me"`

	Total_chunks uint64 //`toml:"total_chunks" comment:"I determine the ammount of chunks, don't edit me"` // 8 bytes 0-7 <- unnecessary now, the max amount of chunks in this version will always be 8192 <=

	// Size of final chunk
	Straggler_size uint64 //`toml:"last_chunk" comment:"I tell the parser where the last chunk is don't edit me"`

	//base 64 encoded byte array of the tree
	Merkleproofs MerkleProofs //`toml:"merkle_proofs" comment:"I make sure no one diddled your chunks, don't touch me plz :("`
}

// Both are Base 64 encoded, consider making helper functions to just automate the retrival of the original hashes and such
type MerkleProofs struct {
	RootHash   string
	B64_Hashes []string
}

// Says size of the actual file encapsulated
func (h *Header) Size() (uint64, uint64) {
	return h.Total_chunks, ((h.Total_chunks - 1) * uint64(mib)) + h.Straggler_size
}

// convert to Json then do it
// probably should be an interface
func Get_size(bytes []byte) (uint64, uint64, error) {
	var Header = Header{}

	err := json.Unmarshal(bytes, &Header)
	if err != nil {
		return 0, 0, errors.New("Not a valid Header")
	}

	chunks, size := Header.Size()

	return chunks, size, nil
}

// swap to Json after upgrading distro
func (h *Header) JSONFY() ([]byte, error) {
	write_me, error := json.Marshal(h)
	if error != nil {
		return []byte{0, 0, 0}, error
	}
	return write_me, error
}

// Creates a file in a directory and makes the directory
// if it doesn't exist
// Apparently in go it doesn't automatically do this you manually have to.
func WriteFile(path string, data []byte, perm os.FileMode) error {
	dir := filepath.Dir(path)
	f_err := os.MkdirAll(dir, perm)

	if f_err != nil {
		return errors.New("Failed to create directories:\n" + f_err.Error())
	}

	f_err = os.WriteFile(path, data, perm)
	if f_err != nil {
		return errors.New("Failed to Write File\n" + f_err.Error())
	}

	return nil
}

// Renames a file in a directory and makes the directory
// if it doesn't exist
// Apparently in go it doesn't automatically do this you manually have to.
func Rename(path string, rename string) error {
	dir := filepath.Dir(rename)
	f_err := os.MkdirAll(dir, 0744) // CHANGE ME

	if f_err != nil {
		return errors.New("Failed to create directories:\n" + f_err.Error())
	}

	f_err = os.Rename(path, rename)
	if f_err != nil {
		return errors.New("Failed to Rename File\n" + f_err.Error())
	}

	return nil
}

// Creates a file in a directory and makes the directory
// if it doesn't exist
// Apparently in go it doesn't automatically do this you manually have to.
func Create(path string) (*os.File, error) {
	dir := filepath.Dir(path)
	f_err := os.MkdirAll(dir, 0744) // CHANGE ME

	if f_err != nil {
		return nil, errors.New("Failed to create directories:\n" + f_err.Error())
	}

	file, f_err := os.Create(path)
	if f_err != nil {
		return nil, errors.New("Failed to Create File\n" + f_err.Error())
	}

	return file, f_err
}

// It's a lil magical, it takes invalid input and makes it valid
// Wish enums were here
// If Favorited it can be permanetly added
// Didn't feel like doing loops, got Lazy and did recursion
func Filename_validator(validate_me string, favorite bool) string {
	var return_me string

	if len(validate_me) >= 252 /* + 1 */ {
		if len(validate_me) <= 254 /* + 1 */ && strings.HasPrefix(validate_me, ".!") {

		} else {
			return ""
		}
	}

	if favorite == false {
		again, state := strings.CutPrefix(validate_me, ".!")
		if state == true {
			again = Filename_validator(again, false)
		}
		return_me = again

	} else {
		if strings.HasPrefix(validate_me, "!.") == false {
			return_me = "!." + validate_me
		}
	}
	return hidden_file_killer(return_me)
}

// Will make sure file isn't hidden, includes recursion too
func hidden_file_killer(die string) string {
	again, state := strings.CutPrefix(die, ".")

	if state == true {
		again = hidden_file_killer(again)
	}

	return again

}


// May make a function for hiding files tho it needs to be on the http endpoint first 
// If you decide against it, increase the limit by uncommenting the code, it's easier to increase than decrease
// Architecture wise
func hidey(){
	
}
