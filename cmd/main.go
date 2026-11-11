package main

// Incorperate git the scope has increased, clean up dead code
import (
	//"fmt"
	//"os"
	//"testing"
	//"github.com/stretchr/testify/assert"
	//"errors"
	//"github.com/Thetruekingofwaffles/pandoria/cmd/chunking"
	"context"
	"flag"
	"log"
	"syscall"
	"github.com/hanwen/go-fuse/v2/fs"
	"github.com/hanwen/go-fuse/v2/fuse"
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

func (r *FileRoot) Getattr(ctx context.Context, fh fs.FileHandle, out * fuse.AttrOut) syscall.Errno {
	out.Mode = 0755
	return 0
}

var _ = (fs.NodeGetattrer)((*FileRoot)(nil))
var _ = (fs.NodeOnAdder)((*FileRoot)(nil))


func main() {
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
	
}

