# pandoria

Chunking Algorithm for Pandoria network.

It constructs a merkle tree of a file in 1MiB chunks and splits the bytes in 1 MiB chunks.
It can be used to split a file into segements of 1 MiB then order and reconstruct the file from these segments.
It verifies integrity against a Merkle Root so you can tell if the file you were given was tampered or not
