
# Pandoria-Chunker

## Goals of the Pandoria Chunker
At the time of development, my main goals are as listed
1. Chunk a file into 1Mib files except in regard to the final block which will be a remainder
2. Develop the tests for future development, to test it against edge cases and ensure maximum stability
3. Zip and compress the chunks in a container (I'm opting for Zip at the moment) that can be Read by a FUSE Mount.
4.  Read it by a Fuse Mount


## Future goals of the Pandoria Chunker
### 1. Make the Chunker more Hash Agnostic
 I hope in the future that the chunker might be a little more agnostic to blake3 specifically. I chose it as my prototype and default hash but since I'm integrating with libp2p anyway I'm not opposed to making an interface and letting other hashes or multihashes being used instead possibly in the future so long as certain rules are maintained.

### 2. Add more compression/container options to the Chunker
I'd love to add more compression and container options to the Chunker especially since the hash of what is in it is just the filename, data, and the Merkletree files for verifying the files send over the Pandoria network so I'd love to develop more container and compression options because realistically anything sent over the network will be sent uncompressed anyway so it's all being stored for the local user.

However this will take extra development but if any other developers would like to contribute I'd love to collaborate in the future.

### 3. Extend the algorithm beyond 8GB
I believe I may have been hasty especially given the large size of 8GB, but I thought it was a good size for older Game ROM's and 1080p quality movies so standard quality of things to be shared over the network before stuff got excessively heavy, however if the network evolves to the point where there are enough users and demand for the 8GB limit to be removed I'd love to potentially make an algorithm that chunks those files too for the I2P network.

### 4. Establish a naming convention
I think it'd be advantageous 

## Non goals of the Pandoria Chunker
### 1. Changing the Chunking algorithm to make it variable or dynamic
A key thing I want to make my chunking Algorithm do is always chunk files in a consistent 1Mib chunks. This is to make it simple for anyone to return a file to the network and for it to assume it's identity as before.

Something I am open to is possibly removing filename from the Pandoria files I generate because that makes the original name of the File part of the Hash, but I also like the idea of having very deliberately labeled files so that Pandoria Files are self describing.

However the consistency of the network is a feature that I'm not willing to compromise long term in a breaking change, every file can consistently be broken into segments and the same file will always break into the same number of fragments. That's a key reason why I limited the network to 8GB. I'm open to expanding in the future but I personally would consider a chunker that expanded past 8GB with it's own custom algorithm to be breaking my protocol at the moment.

### 2. Contain Network Metadata (or excessive file metadata)
I don't want it to contain too much arbitrary metadata in itself because that becomes a very mutable and fluid data that can change and make various hashes inconsistent. I think it should contain the data needed for verification and use of the file and that's it, the file encapsulated can contain metadata or be described by other programs, but the actual container should just contain the filename at most and then Merkleproofs, sizes, and lingering bytes.





