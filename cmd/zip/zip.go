package zip

import (
	"archive/zip"
	"errors"
	"io"
	fs "io/fs"
	"os"

	"github.com/klauspost/compress/zstd"
)

// You should submit a Filename that includes both the Roothash and Merkle Proof
// returns an error
func pandoria_zipper(path string, multihash string) error {
	var zip_err error = nil
	var container = multihash + ".pandoria"
	file := os.NewFile(1, container)

	compress := zstd.ZipCompressor(zstd.WithWindowSize(1<<20), zstd.WithEncoderCRC(false))
	//decompress := zstd.ZipDecompressor()

	zip_writer := zip.NewWriter(file)
	zip_writer.RegisterCompressor(zstd.ZipMethodWinZip, compress)

	// Very powerful and good actually, you can mount to virtually anything with this
	// Even FUSE and network drives and shit
	filesystem := os.DirFS(".")

	files, err := fs.ReadDir(filesystem, path)
	if err != nil {
		zip_err = errors.New("Zipper failed to Read tmp directory.\n")
		return zip_err
	}

	for _, v := range files {
		var filename string = v.Name()
		 
		write_me, opn_err := os.OpenFile(filename, os.O_RDONLY, 0)


		if opn_err != nil {
			zip_err = errors.New("Failed to open file")
		}
		w, header_err := zip_writer.CreateHeader(&zip.FileHeader{
			Name:   v.Name(),
			Method: zstd.ZipMethodWinZip,
		})

		if header_err == nil {
			_, cpy_err := io.Copy(w, write_me)
			if cpy_err != nil {
				errors.New("Failed to copy files")
			}
		} else {
			zip_err = errors.New("Failed to Zip files?")
			return zip_err
		}
	}
	//It's deprecated apparently
	//zip_writer.RegisterCompressor(zstd.ZipMethodPKWare, compress)

	//should be nill
	return zip_err
}

func loop_zip(zip_writer zip.Writer, w io.Writer, filename *string, write_me *os.File) error{
	var return_me error 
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