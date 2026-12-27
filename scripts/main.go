package main

import (
	"flag"
	"fmt"
	"path/filepath"

	// "net/http" // Don't wanna manually implement CURL features ngl someone else can but I don't wanna

	"os"
	"os/exec"
)

func main() {
	var args []string = flag.CommandLine.Args()
	var ip_addr = args[0] // may also be a web domain

	if ip_addr != "--help" {
		switch {
		case args[1] == "--host" && len(args) == 3:
			host_file(args[2], ip_addr)
		case args[1] == "--rename":

		case args[1] == "--delete" && len(args) == 3:

		default:
			fmt.Println("Not a Valid input, run \"--help\"")
		}
	} else {
		fmt.Println("This is a tool for interacting with the Pandoria Network.\n")
		fmt.Println("\"--help\" -- provides the help list, good job bud")
		fmt.Println("--host\" -- Adds a file to the Pandoria Network, it's automatically favorited so it won't be auto deleted, and you can generate a link and share it with people\n\n")
		fmt.Println("\"--rename\" -- Renames a File takes two string arguemnts, the original name (or CID, but just go to your Pandoria directory and look) and a new name")
		fmt.Println("\"--delete\" -- takes the Pandoria Filename of a file and deletes it")
	}
}

// Make it handle the array, it's the most complex one besides rename
func host_file(file string, ip string) {
	info, err := os.Lstat(file) // instead of fs path exist, just try to get the stats
	if err != nil {
		fmt.Println("The path doesn't exist, try putting it in quotations and if that doesn't work you have bigger problems")
	}
	size := info.Size()

	if size > (1 << 20) {
		// large file maker, no HTML form
		name := ip + ":42069/pandoria/large?=filename=" + filepath.Base(file)

		result := exec.Command("curl", "-X", "PUT", "-T", file, name)
		result.Stdout = os.Stdout
		result.Stderr = os.Stderr
		result.Run()

	} else {
		/// small file maker, HTML form
		name := ip + ":42069/pandoria/smallfile"
		put := "\"file=@" + file + "\""

		result := exec.Command("curl", "--form", "-X", "PUT", put, name)
		result.Stdout = os.Stdout
		result.Stderr = os.Stderr
		result.Run()
	}

}

