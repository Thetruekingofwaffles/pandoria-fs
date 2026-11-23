package fuse

import (

	//"bytes"
	//"errors"
	//"io"
	"context"
	"flag"
	"log"
	"os"
	"os/exec"
	"syscall"
	"sync"
	"github.com/hanwen/go-fuse/v3/fs"
	"github.com/hanwen/go-fuse/v3/fuse"
	"errors"
	"archive/zip"
	"github.com/klauspost/compress/zstd"
)

type FileRoot struct {
	fs.Inode
	Mutex sync.RWMutex
}







type PandoriaFile struct {
	fs.Inode
	Mutex sync.RWMutex
	File *os.File
	//Filename string 
	//Inode_num uint64
}

// will need more development if Users host large ammount of files
// prepare for using
func (pf *PandoriaFile) Open(ctx context.Context, flags uint32) (fs.FileHandle, uint32, syscall.Errno){
	return nil, 0, 0
}


// Adds a file, use it to add Files to FileRoot, abstracts stuff
// You decided to add error handeling just because why not ig, shit's finna get more complicated
// 
func (fr *FileRoot) AddFile(ctx context.Context, file_path string, filename string, inodeN uint64) error{
	file, err := os.Open(file_path)
	if err != nil {
		return errors.New("Failed to open File")
	}
	
	z_file, err := zip.OpenReader(file_path)
	z_file.RegisterDecompressor(zstd.ZipMethodWinZip, zstd.ZipDecompressor())
	if err != nil {
		return errors.New("Failed to open the Zip file")
	}

	var file_index map[string]*zip.File = make(map[string] *zip.File)
	for  _, chunk := range z_file.File {
		opened, err := chunk.Open()
		if err != nil {
			return errors.New("Failed to open a Zip chunk")
		}
		file_index[chunk.FileHeader.Name] = chunk
		
	}
	

	
	node := fr.NewPersistentInode(ctx, &PandoriaFile{
		File: file,
		//Filename: filename,
	}, fs.StableAttr{
		Mode: syscall.S_IFREG,
		Ino: 1 + inodeN, // set to 2 if it indexes at 0
	})
	fr.AddChild(filename, node, false)	
	return nil 
}





func (r *FileRoot) OnAdd(ctx context.Context) {
	
	ch := r.NewPersistentInode(
		ctx, &fs.MemRegularFile{
			Data: []byte("I GOTTA GOO NIGGA"),
			Attr: fuse.Attr{
				//Mode: 0644,
				Mode: 0555,
			},
		}, fs.StableAttr{Ino: 2})
	
	r.AddChild("file.txt", ch, false)

} 

func (r *FileRoot) Getattr(ctx context.Context, fh fs.FileHandle, out *fuse.AttrOut) syscall.Errno {
	out.Mode = 0555 // 0755
	return 0
}

var _ = (fs.NodeGetattrer)((*FileRoot)(nil))
var _ = (fs.NodeOnAdder)((*FileRoot)(nil))

var user_home_dir, _ = os.UserHomeDir()
var pandoria_dir string = user_home_dir + "/Pandoria"

// Should start the fuse server, you may move this into a seperate module if it overcomplicates
// Will likely take a context and a channel
func Fuse_server() {

	exec.Command("fusermount", "-zu", pandoria_dir).Run()
	debug := flag.Bool("debug", false, "print debug data")

	opts := &fs.Options{}
	opts.Debug = *debug
	server, err := fs.Mount(pandoria_dir, &FileRoot{}, opts)
	
	if err != nil {
		log.Fatalf("Mount fail %v\n", err)
	}
	server.Wait()
	// Doesn't work you have to handle the OS signal
	defer server.Unmount()
}
