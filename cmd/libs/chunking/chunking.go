package chunking

import (
	"bytes"
	"strconv"
	//"crypto/sha256"
	"crypto/sha3"
	b64 "encoding/base64"
	"encoding/binary"
	"fmt"

	"github.com/cbergoon/merkletree"
	mt "github.com/cbergoon/merkletree"

	//toml "github.com/pelletier/go-toml/v2"

	//"strings"
	"encoding/json/v2"
	"errors"
	"io"
	"math/rand"
	"net/http"
	"os"

	"github.com/multiformats/go-multibase"
	mb "github.com/multiformats/go-multibase"
	"github.com/multiformats/go-multihash"
	mh "github.com/multiformats/go-multihash"
	blake3 "lukechampine.com/blake3"

	zip "archive/zip"
	//fs "io/fs"

	"github.com/klauspost/compress/zstd"
)

// Size of a Megabyte
const mib uint32 = 1048576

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

// needs less padding and stuff
// Consider doing Json, it'll just be read normally and be treated normal
// You can use String if you're serializing it into a human readable format like JSON
type Header struct {
	Version string //`toml:"version" comment:"Don't edit me"`

	Total_chunks uint64 //`toml:"total_chunks" comment:"I determine the ammount of chunks, don't edit me"` // 8 bytes 0-7 <- unnecessary now, the max amount of chunks in this version will always be 8192 <=

	// Size of final chunk
	Straggler_size uint64 //`toml:"last_chunk" comment:"I tell the parser where the last chunk is don't edit me"`

	//base 64 encoded byte array of the tree
	Merkleproofs string //`toml:"merkle_proofs" comment:"I make sure no one diddled your chunks, don't touch me plz :("`
}

// Says size of the actual file encapsulated
func (h *Header) Size() (uint64, uint64) {
	return h.Total_chunks, ((h.Total_chunks - 1) * uint64(mib)) + h.Straggler_size
}

// convert to Json then do it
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

// Chunk of an original file that's labeled
// Validate the hash against the bytes
// You will pad TF outta this bitch and make it constant
type payload struct {
	// 0-7, no offset
	// The index meant to be sortable
	Index uint64 //The index, meant to be sortable

	// Hashes the bytes below, generated at the same time
	// Should always be 32bits encoded to 43 raw url base64 characters
	// 8 - 50
	Hash [hash_length]byte //always should have a length of 43?

	// Always 1 MiB(1048576 bytes) or less, the final one will be the most inconsistent
	// 51 - 1048626
	Bytes [mib]byte // the payload to be concatenated
	//the rest of the bytes are padding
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

	return_buffer := make([]byte, 1048626)
	filled := bytes.NewBuffer(return_buffer)

	error := binary.Write(filled, binary.LittleEndian, p)
	if error != nil {
		return error
	}

	w, error := zipp.CreateHeader(&zip.FileHeader{
		Name:   name, // Find me, only using one character rn but you can change to CHUNK_num later
		Method: zstd.ZipMethodWinZip,
	})

	if error != nil {
		return error
	}
	_, error = w.Write(return_buffer)

	if error != nil {
		return error
	}

	return nil
}

// only applies to <= 1 MiB
func Baby_payload(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)

	error := r.ParseMultipartForm(1 << 20)
	buf := make([]byte, 1<<20)
	if error != nil {
		http.Error(w, "File too big\n", http.StatusBadRequest)
		return
	}
	defer r.MultipartForm.RemoveAll()

	file, name, error := r.FormFile("file")
	var _ = name.Filename //will be saved inside the DB

	if error != nil {
		http.Error(w, error.Error(), http.StatusBadRequest)
		return
	}
	file.Read(buf)

	num_buf := make([]byte, 3)
	sha3_256_hash := sha3.Sum256(buf)
	//var inode int32 =
	int_me, _ := binary.Encode(num_buf, binary.BigEndian, sha3_256_hash)
	// pass into DB, static filename
	var _ uint32 = uint32(int_me)

	encoded_hash, _ := multihash.Encode(sha3_256_hash[:], multihash.SHA3_256)
	filename, _ := multibase.Encode(mb.Base64url, encoded_hash)
	filename = ".pandoria/files/" + filename //+ filepath.Ext(sql_filename)
	os.WriteFile(filename, buf, 0644)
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

func tree_encoder(tree *mt.MerkleTree) (string, error) {
	bytebuffer := make([]byte, 32)
	buffer := bytes.NewBuffer(bytebuffer)
	var error error = binary.Write(buffer, binary.LittleEndian, tree)

	if error != nil {
		return "", error
	}

	return b64.RawURLEncoding.EncodeToString(buffer.Bytes()[:]), nil

}

func tree_decoder(tree string) ([]byte, error) {
	var array []byte = []byte{1, 2, 3} // placeholder

	data, err := b64.RawURLEncoding.DecodeString(tree)
	if err != nil {
		return array, errors.New("Failed to decode string")
	}
	return data, nil
}

func multihash_encode(bytes []byte) (string, error) {
	multihash, err := mh.Encode(bytes, mh.BLAKE3)
	if err != nil {
		return "(make([]byte, 30))", errors.New("Failed to create multihash")
	}

	multibase, b_err := mb.Encode(mb.Base64url, multihash)

	if b_err != nil {
		return "", errors.New("String failed to base encoded somehow?")
	}
	return multibase, nil

}

// curl --request HOSTFILE localhost:8080/pandoria
// or -X
// for files under a 1 MiB this is redundant, use another algorithm nigga, just a simple hash should suffice
func Large_file_maker(w http.ResponseWriter, r *http.Request) {
	var error error
	file := os.NewFile(1, ("./.pandoria/tmp/"+string(rand.Int31()))+".pandoria")
	good_file := false
	defer remove_bad_file(good_file, file.Name())
	zipp := zip.NewWriter(file)
	compress := zstd.ZipCompressor(zstd.WithWindowSize(1<<20), zstd.WithEncoderCRC(false))
	zipp.RegisterCompressor(zstd.ZipMethodWinZip, compress)

	r.Body = http.MaxBytesReader(w, r.Body, 8<<30)
	reader, error := r.MultipartReader()

	if error != nil {
		http_err_gen(w, error)
		return
	}
	var index uint64
	var lingering uint64
	buf := make([]byte, 1<<20)
	hashes := []mt.Content{}
	for {
		chunk_me, error := reader.NextPart()
		if error != nil {
			if error == io.EOF {
				lingering = uint64(len(buf))
				break
			} else {
				http_err_gen(w, error)
				return
			}
		}
		chunk_me.Read(buf)
		zip_me := make_payload(&index, [mib]byte(buf[0:mib]))
		error = zip_me.ToZip(zipp)

		if error != nil {
			http_err_gen(w, error)
			return
		}
		hashes = append(hashes, zip_me)

		index++
	}
	tree, error := merkletree.NewTreeWithOptions(hashes, merkletree.WithRFC6962())
	//mroot := tree.MerkleRoot()

	if error != nil {
		http_err_gen(w, errors.New("Merkle tree failed to be created"))
		return
	}

	wrap_tree, error := tree_encoder(tree)
	if error != nil {
		http_err_gen(w, errors.New("Failed to encode tree"))
		return
	}

	var header Header = Header{version, (index + 1), lingering, wrap_tree}

	jsonn, error := header.JSONFY()

	if error != nil {
		http_err_gen(w, errors.New("Failed to write header file"))
		return
	}

	header_zip, error := zipp.CreateHeader(&zip.FileHeader{
		Name:   "header",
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

	blake_hash := blake3.Sum256(jsonn)

	hashy, _ := multihash.Encode(blake_hash[:], multihash.BLAKE3)
	final, error := multibase.Encode(mb.Base64url, hashy)

	if error != nil {
		http_err_gen(w, error)
		return
	}

	error = os.Rename(file.Name(), "./.pandoria/files/"+final)
	// or just error the result is the same atp but for security do the other
	if error != nil {
		http_err_gen(w, error)
		return
	}
	good_file = true
	fmt.Fprintf(w, `
		File transferred sucessfuly	`)

}

// Cleans up file in case the rename never comes to be
func remove_bad_file(is_good bool, tmp_name string) {
	if is_good != true {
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
