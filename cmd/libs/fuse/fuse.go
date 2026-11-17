package fuse


import (

	//"bytes"
	//"errors"
	//"io"
	"github.com/hanwen/go-fuse/v2/fs"
	"github.com/hanwen/go-fuse/v2/fuse"
	"context"
	"syscall"
	"flag"
	"log"
	"os"
	"os/exec"
	

	
)

type FileRoot struct {
	fs.Inode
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


	exec.Command("fusermount -zu" + pandoria_dir)
	debug := flag.Bool("debug", false, "print debug data")
	flag.Parse()
	if len(flag.Args()) < 1 {
		log.Fatal("Usage:\n hello MOUNTPOINT")
	}
	opts := &fs.Options{}
	opts.Debug = *debug
	server, err := fs.Mount(flag.Arg(0), &FileRoot{}, opts)
	if err != nil {
		log.Fatalf("Mount fail %v\n", err)
	}
	server.Wait()
	// Doesn't work you have to handle the OS signal
	defer server.Unmount()
}