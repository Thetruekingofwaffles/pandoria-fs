package fuseAPI

//holds higher level fuse functions seperate from the low level package
//
import (
	"flag"
	"log"
	"os"
	"os/exec"

	
	"github.com/Thetruekingofwaffles/pandoria-fs/cmd/libs/fuse"

	//"fmt"
	"context"

	fs "github.com/hanwen/go-fuse/v3/fs"
	vf3 "github.com/hanwen/go-fuse/v3/fuse"
)



var user_home_dir, _ = os.UserHomeDir()
var pandoria_dir string = user_home_dir + "/Pandoria"

var Root_node = &fuse.FileRoot{}

// Should start the fuse server, you may move this into a seperate module if it overcomplicates
// Will likely take a context and a channel
func Fuse_server(ctx context.Context, stop context.CancelFunc) {

	exec.Command("fusermount", "-zu", pandoria_dir).Run()
	debug := flag.Bool("debug", false, "print debug data")

	opts := &fs.Options{}
	opts.Debug = *debug
	server, err := fs.Mount(pandoria_dir, Root_node, opts)

	if err != nil {
		log.Fatalf("Mount fail %v\n", err)
	}

	go Unmount_Fuse(ctx, server, stop) // Unmounts when ready
	exec.Command("notify-send", "-u", "normal", "Pandoria", "Pandoria Mount activated presumably?").Run()
	server.Wait() // You'll get the rest of it working another time, you'll just manually force unmount on reboots
	
	//<-ctx.Done()
	//Unmount_Fuse(server)

	// Doesn't work you have to handle the OS signal
	// defer server.Unmount()
}

func Unmount_Fuse(ctx context.Context, server *vf3.Server, stop context.CancelFunc) {
	<- ctx.Done()
	exec.Command("notify-send", "-u", "normal", "Pandoria", "Dismounting . . .").Run()
	server.Shutdown(ctx)
	err := server.Unmount()
	if err != nil {
		panic("Failed to unmount server but was shutting down anyway")
	}
	stop()
	os.Exit(0)
}

// Adds a File to FileRoot, makes it available to Filesystem
func AddF(ctx context.Context, file_path string, filename string, inodeN uint64) error {
	err := Root_node.AddFile(ctx, file_path, filename, inodeN)
	if err == nil {
		exec.Command("notify-send", "-u", "normal", "Pandoria", "File Uploaded Successfully").Run()
	} else {
		exec.Command("notify-send", "-u", "normal", "Pandoria", "Failed to Upload File").Run()
	}
	return err
}


func RenameF(ctx context.Context, old string, new string) error {
	_, err := Root_node.Rename(ctx, old, new)
	return err
}

func DeleteF(ctx context.Context, filename string) (uint64, error){
	primary_key, err := Root_node.Delete(filename)
	return primary_key, err
}