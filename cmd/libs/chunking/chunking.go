package chunking

import (
	"bytes"
	b64 "encoding/base64"
	"encoding/binary"
	"path/filepath"
	
	"github.com/cbergoon/merkletree"
	mt "github.com/cbergoon/merkletree"
	toml "github.com/pelletier/go-toml/v2"

	//"strings"
	"errors"
	"io"
	"math/rand"
	"os"
	"net/http"
	"encoding/json/v2"
	mb "github.com/multiformats/go-multibase"
	mh "github.com/multiformats/go-multihash"
	blake3 "lukechampine.com/blake3"

	zip "archive/zip"
	"github.com/klauspost/compress/zstd"
	fs "io/fs"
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
	Version string `toml:"version" comment:"Don't edit me"`

	Total_chunks uint64 `toml:"total_chunks" comment:"I determine the ammount of chunks, don't edit me"` // 8 bytes 0-7 <- unnecessary now, the max amount of chunks in this version will always be 8192 <=

	// Size of final chunk
	Straggler_size uint64 `toml:"last_chunk" comment:"I tell the parser where the last chunk is don't edit me"`

	//base 64 encoded byte array of the tree
	Merkleproofs string `toml:"merkle_proofs" comment:"I make sure no one diddled your chunks, don't touch me plz :("`
}

// Just holds the filename
// Can change without effecting hash, sanitize it before ever using it
// Is obsolete, decouple filename completely use a sqlite database
type filename struct {
	Filename string
}

// Swap to Json after upgrading distro
func (f *filename) TOMLFY(pathdir string) error {
	write_me, toml_err := toml.Marshal(f)
	if toml_err != nil {
		return toml_err
	}

	write_error := os.WriteFile(pathdir+"filename", write_me, 0644)
	return write_error
}

// swap to Json after upgrading distro
func (e *Header) JSONFY() ([]byte, error) {
	write_me, error := json.Marshal(e)
	if error != nil {
		return []byte{0,0,0}, error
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
	name := string(p.Index)
	
	return_buffer := make([]byte, 1048626)
	filled := bytes.NewBuffer(return_buffer)

	error := binary.Write(filled, binary.LittleEndian, p)
	if error != nil {
		return error
	}

	w, error := zipp.CreateHeader(&zip.FileHeader{
		Name:   name,
		Method: zstd.ZipMethodWinZip,
	})

	if error != nil {
		return error
	}
	w.Write(return_buffer)
	
	if error != nil {
		return error
	}

	return nil
}

// Open the file then stream it into segments of a buffer
// Conisder making an error varient that just encapsulates all of the lesser Errors with a message maybe
func File_chunker(path string) error {
	//max is 10 chars
	var temp_dir = "./.pandoria/tmp/" + string(rand.Int31())
	file, err := os.Open(path)
	if err != nil {
		return errors.New("Failed to open file for chunking")
	}
	defer file.Close()
	var filename filename = filename{filepath.Base(path)}

	name_err := filename.TOMLFY(temp_dir)
	if name_err != nil {
		return errors.New("Failed to save filename")
	}

	buffer := make([]byte, mib)

	//will build the tree
	hashes := []mt.Content{}

	var lingering uint64 = 0

	var index uint64 = 0
	for {
		megabyte, err := file.Read(buffer)
		if err != nil {
			if err == io.EOF {
				break
			}
		} else {
			return err
		}
		chunk := [mib]byte(buffer[0:megabyte])
		payload := make_payload(&index, chunk)

		// Directory name means a lot fix this
		write_error := payload.ToBytes(temp_dir)
		hashes = append(hashes, payload)
		///Analyze this
		if uint32(len(payload.Bytes)) != mib {
			lingering = uint64(len(payload.Bytes))
		}

		if write_error != nil {
			return errors.New("Failed to write Payload chunk")
		}

		index++ //most volatile part of function
	}

	//total_bytes := mib * (index - 1) + lingering

	tree, merkleerr := merkletree.NewTreeWithOptions(hashes, merkletree.WithRFC6962())
	//mroot := tree.MerkleRoot()

	if merkleerr != nil {
		return errors.New("Merkle tree failed to be created")
	}

	wrap_me, encode_err := tree_encoder(tree)
	if encode_err != nil {
		return errors.New("Failed to encode tree")
	}

	var header Header = Header{version, (index + 1), lingering, wrap_me}
	header_error := header.TOMLFY(temp_dir)

	if header_error != nil {
		return errors.New("Failed to write header file")
	}
	header_bytes, _ := os.ReadFile(temp_dir + "header")

	// this error shouldn't be possible from the direct hash
	multibase, _ := multihash_encode(header_bytes)

	var zip_err error = Pandoria_zipper(temp_dir, multibase)
	if zip_err != nil {
		return errors.New("Failed to Zip files")
	}

	defer os.RemoveAll(temp_dir)

	return err // will add more specific return when finished
}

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



func Pandoria_zipper(path string, multihash string) error {
	all_errors := []error{}
	var zip_err error = nil
	var container = multihash + ".pandoria"
	file := os.NewFile(1, container)

	compress := zstd.ZipCompressor(zstd.WithWindowSize(1<<20), zstd.WithEncoderCRC(false))
	//decompress := zstd.ZipDecompressor()

	zip_writer := zip.NewWriter(file)
	zip_writer.RegisterCompressor(zstd.ZipMethodWinZip, compress)

	// Very powerful and good actually, you can mount to virtually anything with this
	// Even FUSE and network drives and shit
	filesystem := os.DirFS("./")

	files, err := fs.ReadDir(filesystem, path)
	if err != nil {
		zip_err = errors.New("Zipper failed to Read tmp directory.\n")
		return zip_err
	}

	for _, v := range files {
		var filename string = v.Name()
		loop_err := loop_zip(*zip_writer, &filename, file)
		all_errors = append(all_errors, loop_err)
	}

	var final_return error = errors.Join(all_errors...)
	return final_return
}

// Hanldes the Zipping of each individual file in the temp directory
func loop_zip(zip_writer zip.Writer, filename *string, write_me *os.File) error{
	var return_me error = nil
	write_me, opn_err := os.OpenFile(*filename, os.O_RDONLY, 0)


	if opn_err != nil {
		return_me = errors.New("Failed to open file")
		return return_me
	}
	w, header_err := zip_writer.CreateHeader(&zip.FileHeader{
		Name:   *filename,
		Method: zstd.ZipMethodWinZip,
	})

	if header_err == nil {
		_, cpy_err := io.Copy(w, write_me)
		if cpy_err != nil {
			return_me = errors.New("Failed to copy files")
			return return_me
		}
	} else {
		return_me = errors.New("Failed to Zip files?")
		return return_me
	}

	return return_me
}



// curl --request HOSTFILE localhost:8080/pandoria
// or -X
func PandoriaFileMaker(w http.ResponseWriter, r *http.Request) error{
	var error error
	file := os.NewFile(1, ("./.pandoria/tmp/" + string(rand.Int31())))
	zipp := zip.NewWriter(file)
	compress := zstd.ZipCompressor(zstd.WithWindowSize(1<<20), zstd.WithEncoderCRC(false))
	zipp.RegisterCompressor(zstd.ZipMethodWinZip, compress)

	r.Body = http.MaxBytesReader(w, r.Body, 8<<30)
	reader, error := r.MultipartReader()
	
	if error != nil {
		return error
	}
	var index uint64
	var lingering uint64
	buf := make([]byte, 1 << 20)
	hashes := []mt.Content{}
	for  {
		chunk_me, error := reader.NextPart()
		if error != nil {
			if error == io.EOF {
				lingering = uint64(len(buf))
				break
			} else {
				return error
			}
		}
		chunk_me.Read(buf)
		zip_me := make_payload(&index, [mib]byte(buf[0:mib]))
		error = zip_me.ToZip(zipp)
		
		if error != nil {
			return error
		}
		hashes = append(hashes, zip_me)
		
		index++
	}
	tree, error := merkletree.NewTreeWithOptions(hashes, merkletree.WithRFC6962())
	//mroot := tree.MerkleRoot()

	if error != nil {
		return errors.New("Merkle tree failed to be created")
	}

	wrap_me, error := tree_encoder(tree)
	if error != nil {
		return errors.New("Failed to encode tree")
	}

	var header Header = Header{version, (index + 1), lingering, wrap_me}
	json, error := header.JSONFY()

	if error != nil {
		return errors.New("Failed to write header file")
	}

	header_zip, error := zipp.CreateHeader(&zip.FileHeader{
		Name:   "header",
		Method: zstd.ZipMethodWinZip,
	})
	
	if error != nil {
		return error
	}
	header_zip.Write(json)
	
	if error != nil {
		return error
	}

	// or just error the result is the same atp but for security do the other
	return nil
}