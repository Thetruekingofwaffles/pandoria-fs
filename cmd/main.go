package main

// Incorperate git the scope has increased, clean up dead code
import (
	//"fmt"
	"errors"
	"os"
	"os/signal"

	//"sync"
	"syscall"

	//"testing"
	//"github.com/stretchr/testify/assert"
	//"errors"
	//"github.com/Thetruekingofwaffles/pandoria/cmd/chunking"

	"context"
	"fmt"
	"net/http"

	"github.com/Thetruekingofwaffles/pandoria-fs/cmd/libs/chunking"

	"github.com/Thetruekingofwaffles/pandoria-fs/cmd/libs/db"
	fuse "github.com/Thetruekingofwaffles/pandoria-fs/cmd/libs/fuse_api"
)

const bind_port = "127.0.0.1" // Bind sort
// Port 42069 Would be interesting

// You're going to run a FUSE mount, Peer to Peer Client, and a a webserver that replies to Signal interrupts and requests
func main() {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	//wait := sync.WaitGroup{}

	// will likely pass this into a Peer to Peer engine too for stopping

	os.RemoveAll("./.pandoria/tmp/") // clear temp directory on restart

	go fuse.Fuse_server(ctx, stop) // never returns is blcoking

	mux := http.NewServeMux()
	mux.HandleFunc("/", handleRoot)
	mux.HandleFunc("/pandoria", handlePandoria)
	mux.HandleFunc("PUT /pandoria/small", chunking.Baby_payload)
	mux.HandleFunc("PUT /pandoria/large", chunking.Large_file_maker)
	mux.HandleFunc("PATCH /pandoria", handleRename)
	mux.HandleFunc("DELETE /pandoria", handleDelete)
	mux.HandleFunc("/settings", handleSettings)

	fmt.Println("Server listening to 8080")
	http.ListenAndServe(bind_port+":42069", mux) // blocking

}

// Only deletes based on filename not based on CID
func handleDelete(w http.ResponseWriter, r *http.Request) {
	var kill_me string
	kill_me = r.URL.Query().Get("kill")

	if kill_me == "" {
		http_err_gen(w, errors.New("No sacrifice provided"))
		return
	}

	// Reverse is easier
	key, ferr := fuse.DeleteF(context.Background(), kill_me)

	if ferr != nil {
		http_err_gen(w, errors.New("Failed to Delete the File in Fuse, make sure you have the FUSE filename exactly right"))
		return
	}

	db_err := db.Delete(uint(key))

	if db_err != nil {
		http_err_gen(w, db_err)
		return
	}

	// finish me

}

// Renames the name of the File in Fuse and in the share link
func handleRename(w http.ResponseWriter, r *http.Request) {
	var og_name string
	var new_name string

	og_name = r.URL.Query().Get("og")
	new_name = r.URL.Query().Get("new")
	if og_name == "" || new_name == "" {
		http_err_gen(w, errors.New("Was missing either the original CID/Filename or a replacement Filename"))
		return
	}

	err := db.Rename_File(og_name, new_name)

	if err != nil {
		http_err_gen(w, err)
		return
	}

	err = fuse.RenameF(context.Background(), og_name, new_name)
	if err != nil {
		http_err_gen(w, errors.New("The DB rename worked but not the Fuse one?"))
		return
	}

}

// A help function
func handleRoot(w http.ResponseWriter, r *http.Request) {

	fmt.Fprintf(w, `
		If you're reading this you probably don't know how to use my tool and are likely just a random user.

		If you aren't using the tool I built to automate this I can just give an explanation I suppose.

		This API has multiple endpoints curently (or in development, but you'll update this when complete)
		that are used for different functions.

		/pandoria
		/settings <- (probably doesn't exist yet, will manage P2P and I2P stuff primarilly, we get to it when we get to it)
		`)
}

// Help Function obsolete decided to do traditional http commands don't use this
func handlePandoria(w http.ResponseWriter, r *http.Request) {

	fmt.Fprintf(w, `
	/pandoria
			^ It's the one that handles most day to day user interaction,
			it allows you to interact with the Pandoria FS and network as a whole whether it be hosting your own files or
			requesting files from the network.

			It uses 5 action verbs that take different Requests in the header:
				GET:
					By copy and pasting an appropriate Pandoria URL you can access files immutable files over the network?
					meaning you can request a file and as long as the hash matches (for the foreseeable future until the current hashing algorith is broken)
					any verified file is mapped consistently to a link. It allows zero trust file sharing. The argument it takes is literally just the URL.

				POST:
					It allows you as an individual to provide content to the network, it automatically favorites the content so it won't be auto deleted,
					and allows it to be accessed by other people. By seeding a file you allow the network to access a file. Every file has a consistent address so if a file is deleted
					and returned to the network it has the same address. You send a payload to the server, it's chunked into an immutable Pandoria file, and it is sitting on the
					network.

				DELETE:
					Self explanatory, it deletes a file and stops your client from caching/seeding it on the network. The file is just gone from Pandoria on your end.

				FAVORITE:
					Marks a file as favorite. By default when Pandoria saves something, it's allowed to be deleted in the future when the file is old to make way for new data.
					However at times a user may want to host content on the network longterm or may have a symlink or reference to the content in some way on their system
					this is the mechanism for doing so.

					This is the lifeblood of the network, it makes a node go from being a temporary cache of content to a reliable source for it,
					it's highly reccomended if you have a file you like a lot on the network to do this
				 	so other peers can access it more readily and it can propogate the network.

				PATCH:
					Self explanatory but confusing if you don't understand the network. Every file you add to the network comes with a filename,
					whether it's within the URL or if it's just the filename associated when uploading a file.

					However, the filename itself isn't part of the file but is a reference to it within your local Pandoria system.
					It is possible to change the name but isn't widely reccomended unless it's a file you hosted.
					Pandoria filenames should strive to be self descriptive by default but if something isn't following standard protocol you can just rename it,
					then whenever you share by link or are seeding the file, it's the filename associated with it.

					In the circumstance that it's a file you want to rename for personal reasons I highly advise you either symlink,
					or copy it out of the directory.

					Copying it makes a duplicate but you have it completely unattached from Pandoria and can use it for whatever you wish(the file isn't immutable now, it's yours).
					Symbolic link keeps the file immutable but saves storage as rather than having
					multiple copies of the same file you are only referencing one file throughout your system.
					This provides benefits as not only is the file immutable, but possesses advanced file integrity,
					as long as the header isn't damaged you can replace a specific segemnt of the file and heal corruption potentially in the future
					(very possible not a feature I'm implementing at this stage).

		`)
}

// A help function
func handleSettings(w http.ResponseWriter, r *http.Request) {

	fmt.Fprintf(w, `
	I don't exist yet and that's ok :)
	When the scope increases to need me for i2p and libp2p related stuff I'll be here, handeling both separetly
		`)
}

// Copied it from chunking for convenience
func http_err_gen(w http.ResponseWriter, error error) {
	http.Error(
		w,
		error.Error(),
		http.StatusBadRequest,
	)
}
