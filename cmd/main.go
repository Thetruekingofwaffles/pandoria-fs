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
	"fmt"
	"log"
	"net/http"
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

func (r *FileRoot) Getattr(ctx context.Context, fh fs.FileHandle, out *fuse.AttrOut) syscall.Errno {
	out.Mode = 0755
	return 0
}

var _ = (fs.NodeGetattrer)((*FileRoot)(nil))
var _ = (fs.NodeOnAdder)((*FileRoot)(nil))

// You're going to run a FUSE mount, Peer to Peer Client, and a a webserver that replies to Signal interrupts and requests
func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("/", handleRoot)

	fmt.Println("Server listening to 8080")
	http.ListenAndServe("127.0.0.1:8080", mux)

}

// A help function
func handleRoot(w http.ResponseWriter, r *http.Request) {

	fmt.Fprintf(w, `If you're reading this you probably don't know how to use my tool and are likely just a random user.

		If you aren't using the tool I built to automate this I can just give an explanation I suppose.

		This API has multiple endpoints curently (or in development, but you'll update this when complete) 
		that are used for different functions.

		/pandoria
			^ It's the one that handles most day to day user interaction, 
			it allows you to interact with the Pandoria FS and network as a whole whether it be hosting your own files or
			requesting files from the network

			It uses 5 action verbs that take different Requests in the header:
				GETFILE: 
					By copy and pasting an appropriate Pandoria URL you can access files immutable files over the network?
					meaning you can request a file and as long as the hash matches (for the foreseeable future until the current hashing algorith is broken)
					any verified file is mapped consistently to a link. It allows zero trust file sharing. The argument it takes is literally just the URL.

				HOSTFILE: 
					It allows you as an individual to provide content to the network, it automatically favorites the content so it won't be auto deleted,
					and allows it to be accessed by other people. By seeding a file you allow the network to access a file. Every file has a consistent address so if a file is deleted
					and returned to the network it has the same address. You send a payload to the server, it's chunked into an immutable Pandoria file, and it is sitting on the network.

				DELETE: 
					Self explanatory, it deletes a file and stops your client from caching/seeding it on the network. The file is just gone from Pandoria on your end.

				FAVORITE: 
					Marks a file as favorite. By default when Pandoria saves something, it's allowed to be deleted in the future when the file is old to make way for new data.
					However at times a user may want to host content on the network longterm or may have a symlink or reference to the content in some way on their system, this is the mechanism for doing so.
					This is the lifeblood of the network, it makes a node go from being a temporary cache of content to a reliable source for it, it's highly reccomended if you have a file you like a lot on the network to do this
				 	so other peers can access it more readily and it can propogate the network.

				RENAME: 
					Self explanatory but confusing if you don't understand the network. Every file you add to the network comes with a filename, whether it's within the URL or if it's just the filename associated when uploading a file.
					However, the filename itself isn't part of the file but is a reference to it within your local Pandoria system. It is possible to change the name but isn't widely reccomended unless it's a file you hosted.
					Pandoria filenames should strive to be self descriptive by default but if something isn't following standard protocol you can just rename it, then whenever you share by link or are seeding the file, it's the filename associated with it.
	
					In the circumstance that it's a file you want to rename for personal reasons I highly advise you either symlink, or copy it out of the directory.
					Copying it makes a duplicate but you have it completely unattached from Pandoria and can use it for whatever you wish(the file isn't immutable now, it's yours). Symbolic link keeps the file
					immutable but saves storage as rather than having multiple copies of the same file you are only referencing one file throughout your system.
					This provides benefits as not only is the file immutable, but possesses advanced file integrity, as long as the header isn't damaged you can replace a specific segemnt of the file and heal corruption potentially in the future (very possible not a feature I'm implementing at this stage).

		`)
}

func handlePandoria(w http.ResponseWriter, r *http.Request) {

	fmt.Fprintf(w, `If you're reading this you probably don't know how to use my tool and are likely just a random user.

		If you aren't using the tool I built to automate this I can just give an explanation I suppose.

		This API has multiple endpoints curently (or in development, but you'll update this when complete) 
		that are used for different functions.

		/pandoria
			^ It's the one that handles most day to day user interaction, 
			it allows you to interact with the Pandoria FS and network as a whole whether it be hosting your own files or
			requesting files from the network

			It uses 5 action verbs that take different Requests in the header:
				GETFILE: 
					By copy and pasting an appropriate Pandoria URL you can access files immutable files over the network?
					meaning you can request a file and as long as the hash matches (for the foreseeable future until the current hashing algorith is broken)
					any verified file is mapped consistently to a link. It allows zero trust file sharing. The argument it takes is literally just the URL.

				HOSTFILE: 
					It allows you as an individual to provide content to the network, it automatically favorites the content so it won't be auto deleted,
					and allows it to be accessed by other people. By seeding a file you allow the network to access a file. Every file has a consistent address so if a file is deleted
					and returned to the network it has the same address. You send a payload to the server, it's chunked into an immutable Pandoria file, and it is sitting on the network.

				DELETE: 
					Self explanatory, it deletes a file and stops your client from caching/seeding it on the network. The file is just gone from Pandoria on your end.

				FAVORITE: 
					Marks a file as favorite. By default when Pandoria saves something, it's allowed to be deleted in the future when the file is old to make way for new data.
					However at times a user may want to host content on the network longterm or may have a symlink or reference to the content in some way on their system, this is the mechanism for doing so.
					This is the lifeblood of the network, it makes a node go from being a temporary cache of content to a reliable source for it, it's highly reccomended if you have a file you like a lot on the network to do this
				 	so other peers can access it more readily and it can propogate the network.

				RENAME: 
					Self explanatory but confusing if you don't understand the network. Every file you add to the network comes with a filename, whether it's within the URL or if it's just the filename associated when uploading a file.
					However, the filename itself isn't part of the file but is a reference to it within your local Pandoria system. It is possible to change the name but isn't widely reccomended unless it's a file you hosted.
					Pandoria filenames should strive to be self descriptive by default but if something isn't following standard protocol you can just rename it, then whenever you share by link or are seeding the file, it's the filename associated with it.
	
					In the circumstance that it's a file you want to rename for personal reasons I highly advise you either symlink, or copy it out of the directory.
					Copying it makes a duplicate but you have it completely unattached from Pandoria and can use it for whatever you wish(the file isn't immutable now, it's yours). Symbolic link keeps the file
					immutable but saves storage as rather than having multiple copies of the same file you are only referencing one file throughout your system.
					This provides benefits as not only is the file immutable, but possesses advanced file integrity, as long as the header isn't damaged you can replace a specific segemnt of the file and heal corruption potentially in the future (very possible not a feature I'm implementing at this stage).

		`)
}





// Should start the fuse server, you may move this into a seperate module if it overcomplicates
// Will likely take a context and a channel
func fuse_server() {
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
