package fuse

// low level API

import (

	//"bytes"
	//"errors"
	//"io"
	"archive/zip"
	b "bytes"
	"context"
	"errors"

	"io"

	"os"

	"strconv"
	"strings"
	"sync"
	"syscall"

	"github.com/Thetruekingofwaffles/pandoria-fs/cmd/libs/db"
	"github.com/Thetruekingofwaffles/pandoria-fs/cmd/libs/shared"
	"github.com/hanwen/go-fuse/v3/fs"
	"github.com/hanwen/go-fuse/v3/fuse"
	"github.com/klauspost/compress/zstd"
)

var _ = (fs.NodeGetattrer)((*FileRoot)(nil))
var _ = (fs.NodeOnAdder)((*FileRoot)(nil))

type FileRoot struct {
	fs.Inode
	// Mutex sync.RWMutex
}

// Adds a file, use it to add Files to FileRoot, abstracts stuff. Maps the FIles to it
// You decided to add error handeling just because why not ig, shit's finna get more complicated
func (fr *FileRoot) AddFile(ctx context.Context, file_path string, filename string, inodeN uint64) error {

	switch {
	case strings.Contains(file_path, ".sPandoria"):

		node := fr.NewPersistentInode(ctx, &sPandoriaFile{Path: file_path},
			fs.StableAttr{
				Mode: syscall.S_IFREG | 0555,
				Ino:  1 + inodeN, // set to 2 if it indexes at 0
			})
		fr.AddChild(filename, node, false)
		return nil
	case strings.Contains(file_path, ".Pandoria"):
		z_file, err := zip.OpenReader(file_path)
		z_file.RegisterDecompressor(zstd.ZipMethodWinZip, zstd.ZipDecompressor())
		if err != nil {
			return errors.New("Failed to open the Zip file")
		}

		var file_index map[string]*zip.File = make(map[string]*zip.File)
		for _, chunk := range z_file.File {
			_, err := chunk.Open() // just verify if they open so u don't check on reads
			if err != nil {
				return errors.New("Failed to open a Zip chunk")
			}
			file_index[chunk.FileHeader.Name] = chunk

		}

		header_b, h_err := file_index["header.json"].Open()
		if h_err != nil {
			return errors.New("Failed to read header?")
		}
		defer header_b.Close()

		// ignore errors because chunking does validation internally
		bytes, _ := io.ReadAll(header_b)
		chunks, size, err := shared.Get_size(bytes)

		if err != nil {
			return errors.New("Failed to get the header File size")
		}

		z_file.Close()
		node := fr.NewPersistentInode(ctx, &PandoriaFile{
			Container: ZipContainer{
				Path: file_path,
			},
			Size:   size,
			Chunks: chunks,
		}, fs.StableAttr{
			Mode: syscall.S_IFREG | 0555,
			Ino:  1 + inodeN, // set to 2 if it indexes at 0
		})
		fr.AddChild(filename, node, false)
		return nil

	default:
		return errors.New("The File isn't a Pandoria file somehow?")
	}
}

// Should initalize Filesystem with data from database
func (fr *FileRoot) OnAdd(ctx context.Context) {
	loop_us := db.Get_Files()

	for _, v := range loop_us {
		filename, file_path, inode := v.BuildFilesystem()

		// Not ready yet, rengineer Chunking filenames
		fr.AddFile(ctx, file_path, filename, uint64(inode))
	}

}

func (r *FileRoot) Getattr(ctx context.Context, fh fs.FileHandle, out *fuse.AttrOut) syscall.Errno {
	out.Mode = 0555 // 0755

	return 0
}

/*
func (fr *FileRoot) Locker() {
	fr.Mutex.Lock()
}

func (fr *FileRoot) UnLocker() {
	fr.Mutex.UnLock()
}
*/

// Add functionality for loopback MiB files too
// Returns Primary Key so Database can delete
func (fr *FileRoot) Delete(filename string) (uint64, error) {
	file := fr.EmbeddedInode().GetChild(filename)

	if file == nil {
		return 0, errors.New("Failed to find File")
	}

	PandoriaFile := file.Operations().(*PandoriaFile)
	db_key := PandoriaFile.StableAttr().Ino - 1

	PandoriaFile.Mutex.Lock()
	/*  err := PandoriaFile.Destructor.Close()
	if err != nil {
		return 0, errors.New("Failed to close the underyling zip FIle, and I don't know why")
	}
	*/
	fr.RmChild(filename)
	PandoriaFile.Mutex.Unlock() // Might fail because value doesn't exist
	return db_key, nil
}

// Add functionality for loopback MiB files too
func (fr *FileRoot) Rename(filename string, new_name string) (uint64, error) {
	file := fr.EmbeddedInode().GetChild(filename)

	if file == nil {
		return 0, errors.New("Failed to find File")
	}

	PandoriaFile := file.Operations().(*PandoriaFile)
	db_key := PandoriaFile.StableAttr().Ino - 1

	PandoriaFile.Mutex.Lock()
	fr.MvChild(filename, &fr.Inode, new_name, false)
	PandoriaFile.Mutex.Unlock() // Might fail because value doesn't exist
	return db_key, nil
}

// Make a loopback file for Pandoriafiles <= 1MiB

type sPandoriaFile struct {
	fs.Inode
	Path string
	// I'd consider adding a mutex but idk how to integrate it with
	// Open method

}

func (pf *sPandoriaFile) Open(ctx context.Context, flags uint32) (fs.FileHandle, uint32, syscall.Errno) {
	file, f_err := os.Open(pf.Path)
	if f_err != nil {
		return nil, 0, 0
	}
	handle := fs.NewLoopbackFileFromOS(file)
	return handle, 0, 0

}

// Metadata and useful stuff for filesystem
func (r *sPandoriaFile) Getattr(ctx context.Context, fh fs.FileHandle, out *fuse.AttrOut) syscall.Errno {
	file_info, err := os.Lstat(r.Path)
	if err != nil {
		out.Mode = 0555
		return 0
	}

	out.Mode = 0555 // 0755
	out.Size = uint64(file_info.Size())
	return 0

}

// Eventually you'll need to redesign this
// Make a smaller struct possibly that encapsulates the map and the destructor perhaps with a way to call it and then you return a reference to this object until release
// Key issue is what if multiple people are reading? Maybe use a sync waitgroup so the relase doesn't trigger until it's at one
// May be able to introduce bhavior so every instance just removes from it until the last is truly at one then it's deleted.
type PandoriaFile struct {
	fs.Inode

	Refs      uint         // How many people have this struct open
	Opened    bool         // Says if the Destructor pointer is nil or not
	Container ZipContainer // exists for cleaning up in deletion
	Mutex     sync.Mutex

	// Filename string
	Size   uint64
	Chunks uint64
	// Could port lingering but fuck that not rn
}

func (pf *PandoriaFile) Closer() {
	pf.Mutex.Lock()
	if pf.Refs > 0 && pf.Opened == true {
		pf.Refs--
		if pf.Refs == 0 {
			pf.Opened = false
			pf.Container.Close()
		}
	}
	pf.Mutex.Unlock()
}

// Will be used for handling the underlying ZipFile
// Should have nil fields until opened and Nil again when closed
type ZipContainer struct {
	Path       string          // The path that is going to open the file
	Destructor *zip.ReadCloser // Will regularly be nil to avoid holding file descriptors
	File       map[string]*zip.File
}

// Opens a genuinely unopened ZipContainer, run it when both the references are 0 and the opened state is zero
// They should always correlate it's redundancy
func (zc *ZipContainer) OpenFile() error {
	z_file, err := zip.OpenReader(zc.Path)
	z_file.RegisterDecompressor(zstd.ZipMethodWinZip, zstd.ZipDecompressor())
	if err != nil {
		return errors.New("Failed to open the Zip file")
	}

	var file_index map[string]*zip.File = make(map[string]*zip.File)
	for _, chunk := range z_file.File {
		_, err := chunk.Open() // just verify if they open so u don't check on reads
		if err != nil {
			return errors.New("Failed to open a Zip chunk")
		}
		file_index[chunk.FileHeader.Name] = chunk

	}
	zc.Destructor = z_file
	zc.File = file_index
	return nil
}

// When the container isn't being by anyone it's file descriptor is gone
// When closed the map is pointing to garbage data, DO NOT USE IT
func (zc *ZipContainer) Close() {
	zc.Destructor.Close()
}

// Will continue to add attributes to make the FUSE system metadata better
// Maybe modify the header file somewhat too or leverage the DB more.
func (r *PandoriaFile) Getattr(ctx context.Context, fh fs.FileHandle, out *fuse.AttrOut) syscall.Errno {
	out.Mode = 0555 // 0755
	out.Size = r.Size
	return 0

}

// will need more development if Users host large ammount of files
// prepare for using
func (pf *PandoriaFile) Open(ctx context.Context, flags uint32) (fs.FileHandle, uint32, syscall.Errno) {

	pf.Mutex.Lock()
	defer pf.Mutex.Unlock()
	if pf.Refs == 0 && pf.Opened == false {
		pf.Container.OpenFile()
		pf.Refs++
		pf.Opened = true
	} else if pf.Refs > 0 && pf.Opened == true {
		pf.Refs++
	}

	return pf, fuse.FOPEN_KEEP_CACHE, 0
}

func (pf *PandoriaFile) Read(ctx context.Context, dest []byte, off int64) (fuse.ReadResult, syscall.Errno) {

	var reader_err error
	full_payload := make([]byte, 1048632)

	if off >= int64(pf.Size) {

		return fuse.ReadResultData(nil), 0

	}
	//len := len(dest)

	start_chunk := off / (1 << 20)
	start_spot := (off % (1 << 20)) + 51
	last_chunk := pf.Size - ((pf.Chunks - 1) * 1 << 20) // if it doesn't work just re add it in again, you tweaked the algorithm

	const end int = 1048627
	var start bool = true
	var written int = 0
	for {

		sc := strconv.Itoa(int(start_chunk))

		bytes := pf.Container.File[sc]
		read_me, err := bytes.Open()

		if err != nil {

			return fuse.ReadResultData(nil), 0
		}

		// Fix this
		_, err = io.ReadFull(read_me, full_payload)

		if err != nil {
			if err == io.EOF || err == io.ErrUnexpectedEOF {

			} else {
				return fuse.ReadResultData(nil), 0
			}

		}

		if start == true {
			chunk := full_payload[start_spot:end]
			start = false
			reader := b.NewReader(chunk)
			just_written, r_err := io.ReadFull(reader, dest[written:])
			reader_err = r_err
			written += just_written
		} else if start_chunk == int64(pf.Chunks) {
			chunk := full_payload[51:last_chunk]
			reader := b.NewReader(chunk)
			just_written, r_err := io.ReadFull(reader, dest[written:])
			reader_err = r_err
			written += just_written
		} else {
			chunk := full_payload[51:end]
			reader := b.NewReader(chunk)
			just_written, r_err := io.ReadFull(reader, dest[written:])
			reader_err = r_err
			written += just_written
		}

		switch {
		case reader_err == io.ErrUnexpectedEOF:
			read_me.Close()
			start_chunk += 1
		case reader_err == io.EOF && start_chunk != int64(pf.Chunks):
			read_me.Close()

			return fuse.ReadResultData(dest[:written]), 0
		case reader_err == nil:
			read_me.Close()

			return fuse.ReadResultData(dest[:written]), 0
		default:
			read_me.Close()

			return fuse.ReadResultData(nil), syscall.EIO

		}

	}
}

func (pf *PandoriaFile) Release(ctx context.Context, f fs.FileHandle) syscall.Errno {
	pf.Mutex.Lock()
	defer pf.Mutex.Unlock()
	if pf.Refs > 0 && pf.Opened == true {

		pf.Refs--
		if pf.Refs == 0 {
			pf.Opened = false
			pf.Container.Close()
			pf.Container.File = make(map[string]*zip.File, 0) // It's empty now presumably frees up pointers
		}

	}

	return 0
}
