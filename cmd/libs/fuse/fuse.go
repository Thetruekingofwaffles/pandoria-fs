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
)

type FileRoot struct {
	fs.Inode
	Mutex sync.RWMutex
}







type PandoriaFile struct {
	fs.Inode
	Mutex sync.RWMutex
	File *os.File
	Filename string 
	//Inode_num uint64
}

// broken try again
func (fr *PandoriaFile) AddFile(ctx context.Context, file_path string, filename string, inodeN uint64){
	fr.Mutex.Lock()
	file, err := os.Open(file_path)
	fr.File = file
	fr.Filename = filename
	fr.Inode_num = inodeN
	fr.Mutex.Unlock()
	if err != nil {
		panic("failed to open file, should be graceful later fuse")
	}
	node := fr.NewPersistentInode(ctx, &FileRoot{}, fs.StableAttr{Mode: syscall.S_IFREG, Ino: fr.Inode_num})
	fr.AddChild(fr.Filename, node, false)
}

func (fr *FileRoot) AddFile(ctx context.Context, file_path string, filename string, inodeN uint64){
	file, err := os.Open(file_path)
	if err != nil {
		panic("Failed to exit file, gracefully handle later")
	}
	node := fr.NewPersistentInode(ctx, PandoriaFile{
		File: file,
		Filename: filename,
		
	})
}





func (r *FileRoot) OnAdd(ctx context.Context) {
	
	ch := r.NewPersistentInode(
		ctx, &fs.MemRegularFile{
			Data: []byte("I GOTTA GOO NIGGA"),
			Attr: fuse.Attr{
				Mode: 0644,
			},
		}, fs.StableAttr{Ino: 2})
	
	r.AddChild("file.txt", ch, false)

}

func (r *FileRoot) Getattr(ctx context.Context, fh fs.FileHandle, out *fuse.AttrOut) syscall.Errno {
	out.Mode = 0755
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
