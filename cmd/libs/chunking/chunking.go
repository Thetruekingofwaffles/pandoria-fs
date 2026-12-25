package chunking

import (
	"bytes"
	"strconv"

	//"crypto/sha256"
	//"crypto/sha3"
	"context"
	b64 "encoding/base64"
	"encoding/binary"

	//"encoding/json"
	"fmt"

	"github.com/Thetruekingofwaffles/pandoria-fs/cmd/libs/db"
	fuse "github.com/Thetruekingofwaffles/pandoria-fs/cmd/libs/fuse_api"
	"github.com/Thetruekingofwaffles/pandoria-fs/cmd/libs/shared"

	mt "github.com/cbergoon/merkletree"

	//toml "github.com/pelletier/go-toml/v2"

	//"strings"

	"errors"
	"io"
	"math/rand"
	"net/http"
	"os"

	blake3 "lukechampine.com/blake3"

	zip "archive/zip"
	//fs "io/fs"

	"github.com/klauspost/compress/zstd"
)

// Size of a Megabyte
const mib uint32 = 1048576 // 1 << 20

// Size of Blake3 256 hash encoded into Base64
// 44 Charscters all ASCII url valid
const hash_length uint8 = 43

// You want to set an upper file limit so you can do a different algorithm
// for large files later (Set it to a set amount of GB)
// Current Maximum is 8 GiB, but is literally sleeping for a full 16
const max_file_size uint64 = (1024 * 1024 * 1024) * 8 // + 8

// Change this when significant changes happen
const version string = "0.0.1"
const header_filename string = "header.json"

var user_home_dir, _ = os.UserHomeDir()

// Chunk of an original file that's labeled
// Validate the hash against the bytes
// You will pad TF outta this bitch and make it constant
type payload struct {
	// 0-7, no offset
	// The index meant to be sortable
	Index uint64 //The index, meant to be sortable

	// mt_builder the bytes below, generated at the same time
	// Should always be 32bits encoded to 43 raw url base64 characters
	// 8 - 50
	Hash [hash_length]byte //always should have a length of 43?

	// Always 1 MiB(1048576 bytes) or less, the final one will be the most inconsistent
	// 51 - 1048626
	Bytes [mib]byte // the payload to be concatenated
	//the rest of the bytes are padding
}

func (payload *payload) MarshalBinary() ([]byte, error) {
	decode, _ := b64.RawURLEncoding.DecodeString(string(payload.Hash[:]))
	return decode, nil
}
func (payload *payload) UnmarshalBinary(data []byte) error {
	var buf []byte = make([]byte, 43)
	b64.RawURLEncoding.Encode(data, buf)
	payload.Hash = [43]byte(buf)

	return nil
}

// Should be impossible to fail
// If it fails be concerned
func (payload payload) CalculateHash() ([]byte, error) {
	// An error should be genuinely impossible
	// Consider blanking out the unnecessary error fields, scrutinize the code
	decode, _ := b64.RawURLEncoding.DecodeString(string(payload.Hash[:]))

	return decode, nil
}

func (dpayload payload) Equals(other mt.Content) (bool, error) {
	otherpayload, ok := other.(payload)
	if ok != true {
		return false, errors.New("Not a Payload")
	}

	return dpayload.Hash == otherpayload.Hash, nil
}

// Compress payload and write
func (p *payload) ToZip(zipp *zip.Writer) error {
	name := strconv.Itoa(int(p.Index))

	return_buffer := make([]byte, 0, 1048626)
	filled := bytes.NewBuffer(return_buffer)

	err := binary.Write(filled, binary.LittleEndian, p)
	if err != nil {
		return err
	}

	w, err := zipp.CreateHeader(&zip.FileHeader{
		Name:   name, // Find me, only using one character rn but you can change to CHUNK_num later
		Method: zstd.ZipMethodWinZip,
	})

	if err != nil {
		return err
	}
	_, err = w.Write(filled.Bytes())

	if err != nil {
		return err
	}

	return nil
}

// only applies to <= 1 MiB
func Baby_payload(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	var tag1 string
	var tag2 string
	var tag3 string

	error := r.ParseMultipartForm(1 << 20)
	buf := make([]byte, 1<<20)
	if error != nil {
		http.Error(w, "File too big\n", http.StatusBadRequest)
		return
	}
	defer r.MultipartForm.RemoveAll()

	file, name, error := r.FormFile("file")

	var db_filename = name.Filename //will be saved inside the DB

	if error != nil {
		http.Error(w, error.Error(), http.StatusBadRequest)
		return
	}

	num, err := file.Read(buf)

	if num <= 0 || err != nil {
		http_err_gen(w, errors.New("FAILED TO READ BUFFER"))
		return
	}

	tag1 = r.FormValue("tag1")
	tag2 = r.FormValue("tag2")
	tag3 = r.FormValue("tag3")

	blake_256_hash := blake3.Sum256(buf)

	filename := b64.RawURLEncoding.EncodeToString(blake_256_hash[:])
	filename = "./.pandoria/files/" + filename + ".sPandoria" //+ filepath.Ext(sql_filename)

	// prevent it from being added twice
	// 
	
	
	ferr := shared.WriteFile(filename, buf, 0644)

	if ferr != nil {
		http_err_gen(w, errors.New("FAILED TO SAVE FILE\n"+ferr.Error()))
		return
	}

	db_filename = shared.Filename_validator(db_filename, true)
	
	id, db_err := db.Create_file(filename, db_filename, tag_validator(tag1), tag_validator(tag2), tag_validator(tag3))
	if db_err == nil {
		fuse_err := fuse.AddF(context.Background(), filename, db_filename, uint64(id))
	
		if fuse_err != nil {
			http_err_gen(w, errors.New("Fuse failed somewhere"))
			return
		}	
	}
	
	fmt.Fprintf(w, `
		File transferred sucessfuly	`)
}

// make a standard interface eventually ts isn't sustainable I think
func make_payload(index *uint64, load [mib]byte) payload {
	blake_hash := blake3.Sum256(load[:])

	encoded_hash := []byte(b64.RawURLEncoding.EncodeToString(blake_hash[:]))

	save_me := payload{*index, [hash_length]byte(encoded_hash), load}
	return save_me
}

// curl --request HOSTFILE localhost:8080/pandoria
// or -X
// needs heavy refactory
// Need to add the tags in here too maybe
func Large_file_maker(w http.ResponseWriter, r *http.Request) {
	//mt.RegisterContent(payload{})

	//var err error
	var tag1 string
	var tag2 string
	var tag3 string
	//var nfirst_read = false
	var db_filename string

	file, c_err := shared.Create("./.pandoria/tmp/" + strconv.Itoa(int(rand.Int31())) + ".pandoria")
	if c_err != nil {
		http_err_gen(w, c_err)
		return
	}
	good_file := false
	defer remove_bad_file(&good_file, file.Name())
	zipp := zip.NewWriter(file)
	compress := zstd.ZipCompressor(zstd.WithWindowSize(1<<20), zstd.WithEncoderCRC(false))

	zipp.RegisterCompressor(zstd.ZipMethodWinZip, compress)
	var index uint64
	//var r_err error
	var lingering uint64
	buf := make([]byte, 1<<20) // added 0 and a capacity so you the length actualy correlates to lingering
	mt_builder := []mt.Content{}
	hashes := []string{}

	
	r.Body = http.MaxBytesReader(w, r.Body, 8<<30)
	defer r.Body.Close()

	parameters := r.URL.Query()
	tag1 = parameters.Get("tag1")
	if len(tag1) > 10 {
		tag1 = ""
	}

	tag2 = parameters.Get("tag2")
	if len(tag2) > 10 {
		tag2 = ""
	}

	tag3 = parameters.Get("tag3")
	if len(tag3) > 10 {
		tag3 = ""
	}

	db_filename = parameters.Get("filename")
	if db_filename == "" {
		http_err_gen(w, errors.New("There is no filename"))
		return
	}

	// add a flag to determine if the chunks should be compressed or not via filename, make seperate zipping algorithm too

	for {
		n, err := io.ReadFull(r.Body, buf[:])

		if n > 0 {
			bytes := [mib]byte(buf[:])
			var payload payload = make_payload(&index, bytes)
			payload.ToZip(zipp)
			mt_builder = append(mt_builder, payload)

			encoded_hash := b64.RawURLEncoding.EncodeToString(payload.Hash[:])
			hashes = append(hashes, encoded_hash)
			//fmt.Println(blake3.Sum256(buf))
			//fmt.Println(blake3.Sum256(bytes[:]))
			
			index++ //might move this above too
		}

		if err == io.EOF || err == io.ErrUnexpectedEOF {
			lingering = uint64(n)
			break
		} else if err != nil {
			http_err_gen(w, errors.New("Failed to zip chunk\n"+err.Error()))
			return
		}
		// fmt.Println(index)
		

	}

	if index <= 1 {
		http_err_gen(w, errors.New("File is less than or equal to 1 MiB, use small chunker instead"))
	}

	tree, error := mt.NewTreeWithOptions(mt_builder, mt.WithRFC6962())
	//mroot := tree.MerkleRoot()

	if error != nil {
		http_err_gen(w, errors.New("Merkle tree failed to be created"))
		return
	}

	//wrap_tree, error := json.Marshal(tree)
	root_hash := b64.RawURLEncoding.EncodeToString(tree.MerkleRoot())

	var header shared.Header = shared.Header{Version: "Orignal-Blake3",
		Total_chunks:   (index), // removing the plus 1 for now, legacy bad code possibly
		Straggler_size: lingering,
		Merkleproofs:   shared.MerkleProofs{
			RootHash: root_hash,
			B64_Hashes: hashes,
		},
	}

	jsonn, jerror := header.JSONFY()

	if jerror != nil {
		http_err_gen(w, errors.New("Failed to write header file\n"+jerror.Error()))
		return
	}

	header_zip, error := zipp.CreateHeader(&zip.FileHeader{
		Name:   "header.json",
		Method: zip.Store,
	})

	if error != nil {
		http_err_gen(w, error)
		return
	}
	_, error = header_zip.Write(jsonn)

	if error != nil {
		http_err_gen(w, error)
		return
	}
	z_err := zipp.Close()
	if z_err != nil {
		http_err_gen(w, errors.New("Failed to write central directory\n"+z_err.Error()))
		return
	}

	blake_hash := blake3.Sum256(jsonn)

	final := "./.pandoria/files/" + b64.RawURLEncoding.EncodeToString(blake_hash[:]) + ".Pandoria"
	// labels it as a standard PandoriaFile > 1 MiB
	error = shared.Rename(file.Name(), final)
	// or just error the result is the same atp but for security do the other
	if error != nil {
		http_err_gen(w, error)
		return
	}

	db_filename = shared.Filename_validator(db_filename, true)
	
	id, db_err := db.Create_file(final, db_filename, tag_validator(tag1), tag_validator(tag2), tag_validator(tag3))

	if db_err == nil {
		fuse_err := fuse.AddF(context.Background(), final, db_filename, uint64(id))
	
		if fuse_err != nil {
			http_err_gen(w, errors.New("Fuse failed somewhere"))
			return
		}
	
		good_file = true
		
	}

	fmt.Fprintf(w, `
		File transferred sucessfuly	`)	
	

}

// Cleans up file in case the rename never comes to be
func remove_bad_file(is_good *bool, tmp_name string) {
	if *is_good != true {
		os.Remove(tmp_name)
	}

}

func http_err_gen(w http.ResponseWriter, error error) {
	http.Error(
		w,
		error.Error(),
		http.StatusBadRequest,
	)
}

func tag_validator(tag string) string {
	if len(tag) <= 10 {
		return tag
	}
	return ""
}
