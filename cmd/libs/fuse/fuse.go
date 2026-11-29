package fuse

import (

	//"bytes"
	//"errors"
	//"io"
	"archive/zip"
	b "bytes"
	"context"
	"errors"
	"flag"
	"io"
	"log"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"sync"
	"syscall"

	"github.com/Thetruekingofwaffles/pandoria-fs/cmd/libs/chunking"
	"github.com/Thetruekingofwaffles/pandoria-fs/cmd/libs/db"
	"github.com/hanwen/go-fuse/v3/fs"
	"github.com/hanwen/go-fuse/v3/fuse"
	"github.com/klauspost/compress/zstd"
)


type FileRoot struct {
	fs.Inode
	// Mutex sync.RWMutex
}

/*
func (fr *FileRoot) Locker() {
	fr.Mutex.RLock()
}

func (fr *FileRoot) UnLocker() {
	fr.Mutex.RUnlock()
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
	err := PandoriaFile.Destructor.Close()
	if err != nil {
		return 0, errors.New("Failed to close the underyling zip FIle, and I don't know why")
	}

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

type PandoriaFile struct {
	fs.Inode
	Destructor *zip.ReadCloser // exists for cleaning up in deletion
	Mutex      sync.RWMutex
	File       map[string]*zip.File
	//Filename string
	Size   uint64
	Chunks uint64
	// Could port lingering but fuck that not rn
}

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

// Every chunk holds 1MiB except the last
/*
type PandoriaReader struct {
	size   uint64
	chunks map[string]*zip.File
	index  int64
}
*/

// will need more development if Users host large ammount of files
// prepare for using
func (pf *PandoriaFile) Open(ctx context.Context, flags uint32) (fs.FileHandle, uint32, syscall.Errno) {
	return nil, fuse.FOPEN_KEEP_CACHE, 0
}

func (pf *PandoriaFile) Read(ctx context.Context, dest []byte, off int64) (fuse.ReadResult, syscall.Errno) {
	//pf.Mutex.RLocker()

	var reader_err error
	full_payload := make([]byte, 1048632)

	if off >= int64(pf.Size) {
		pf.Mutex.RUnlock()
		return fuse.ReadResultData(nil), 0

	}
	//len := len(dest)

	start_chunk := off / (1 << 20)
	start_spot := (off % (1 << 20)) + 51
	last_chunk := pf.Size - ((pf.Chunks - 1) * 1 << 20)

	const end int = 1048627
	var start bool = true
	var written int = 0
	for {

		sc := strconv.Itoa(int(start_chunk))

		bytes := pf.File[string(sc)]
		read_me, err := bytes.Open()

		if err != nil {
			//pf.Mutex.RUnlock()
			return fuse.ReadResultData(nil), 0
		}

		_, err = read_me.Read(full_payload)

		if err != nil {
			//pf.Mutex.RUnlock()
			return fuse.ReadResultData(nil), 0
		}

		if start == true {
			chunk := full_payload[start_spot:end]
			start = false
			reader := b.NewReader(chunk)
			just_written, r_err := io.ReadFull(reader, dest)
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
			//pf.Mutex.RUnlock()
			return fuse.ReadResultData(dest[:written]), 0
		case reader_err == nil:
			read_me.Close()
			//pf.Mutex.RUnlock()
			return fuse.ReadResultData(dest[:written]), 0
		default:
			read_me.Close()
			//pf.Mutex.RUnlock()
			return fuse.ReadResultData(nil), syscall.EIO

		}

	}
}

// Adds a file, use it to add Files to FileRoot, abstracts stuff. Maps the FIles to it
// You decided to add error handeling just because why not ig, shit's finna get more complicated
func (fr *FileRoot) AddFile(ctx context.Context, file_path string, filename string, inodeN uint64) error {

	switch {
	case strings.Contains(file_path, ".sPandoria"):

		node := fr.NewPersistentInode(ctx, &sPandoriaFile{Path: file_path},
			fs.StableAttr{
				Mode: syscall.S_IFREG,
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

		header_b, _ := file_index["header"].Open()
		defer header_b.Close()

		// ignore errors because chunking does validation internally
		bytes, _ := io.ReadAll(header_b)
		chunks, size, err := chunking.Get_size(bytes)

		if err != nil {
			return errors.New("Failed to get the header File size")
		}

		node := fr.NewPersistentInode(ctx, &PandoriaFile{
			Destructor: z_file,
			File:       file_index,
			Size:       size,
			Chunks:     chunks,
		}, fs.StableAttr{
			Mode: syscall.S_IFREG,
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

var _ = (fs.NodeGetattrer)((*FileRoot)(nil))
var _ = (fs.NodeOnAdder)((*FileRoot)(nil))

var user_home_dir, _ = os.UserHomeDir()
var pandoria_dir string = user_home_dir + "/Pandoria"

var Root_node = &FileRoot{}

// Should start the fuse server, you may move this into a seperate module if it overcomplicates
// Will likely take a context and a channel
func Fuse_server(ctx context.Context) {

	exec.Command("fusermount", "-zu", pandoria_dir).Run()
	debug := flag.Bool("debug", false, "print debug data")

	opts := &fs.Options{}
	opts.Debug = *debug
	server, err := fs.Mount(pandoria_dir, Root_node, opts)

	if err != nil {
		log.Fatalf("Mount fail %v\n", err)
	}
	server.Wait() // You'll get the rest of it working another time, you'll just manually force unmount on reboots

	//<-ctx.Done()
	//Unmount_Fuse(server)

	// Doesn't work you have to handle the OS signal
	// defer server.Unmount()
}

func Unmount_Fuse(server *fuse.Server) {
	server.Unmount()
}

// Adds a File to FileRoot, makes it available to Filesystem
func AddF(ctx context.Context, file_path string, filename string, inodeN uint64) error {
	err := Root_node.AddFile(ctx, file_path, filename, inodeN)
	return err
}