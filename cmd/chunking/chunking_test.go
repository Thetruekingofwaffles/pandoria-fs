package chunking_test

import (
	"os"
	"testing"

	"github.com/Thetruekingofwaffles/pandoria/cmd/chunking"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	//"errors"
)

// Make it an official testing function eventually
func Test_chunking(t *testing.T) {
	const filename string = "/home/thetruekingofwaffles/Documents/Your_Programs_Mason/go_programs/pandoria/cmd/chunking/test_assets/Karl_Marx.jpg"

	file, err := os.ReadFile(filename)
	require.NoError(t, err, "Failed to open file {}", err)

	x := chunking.Mib_chunker(file)
	y := chunking.Mib_concat(x)

	assert.Equal(t, file, y, "Chunking and concatanation failed")

	error := os.WriteFile("/home/thetruekingofwaffles/Documents/Your_Programs_Mason/go_programs/pandoria/cmd/chunking/test_assets/new_Karl_Marx.jpg", y, 0644)
	require.NoError(t, error, "Failed to write file")
	//fmt.Println("It worked")

}
