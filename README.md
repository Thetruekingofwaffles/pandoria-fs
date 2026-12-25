# Pandoria-Filesystem (Pandoria-fs)

## Table of Contents

[Contributing](contributing.md)
[Naming Conventions for Pandoria](Naming.md)
[My current goals/thought process](TF_IS_HE_DOIN.md)
[What is it ?](# What is the Pandoria Filesystem?)
[Why Does it exist?](# What is the Pandoria Filesystem?)
[What Weaknesses](# What are it's weaknesses (as of this moment))

## What is the Pandoria Filesystem?

The Pandoria Filesystem is a gateway to the Pandoria Archive, a tool meant for sharing files in a no-trust decentralized way that prevents one party from being the choke point on content. It's purpose is to facilitate the free spread of information while being resistant to censorship whether it be physically or ideologically.

In it's most distilled form it is a Content addressed overlay network on top of I2P that maps CID's to Blobs. Ultimately besides the data embeded in the file nothing is set in stone (not even the filename), but because of it's content addressed nature every CID should be unique to each file (Blake3 is still a secure algorithm as of 2026).

## Why Does the Pandoria Filesystem exist?

### It propagates content

The Pandoria Filesystem exists to propagate content to others in a decentralized way that is hard to censor, simply by accessing content you automatically cache it, which makes censorship much harder because unlike a client server connection, killing the original host doesn't necessarily stop the flow of vital information.

### It allows people to host content anonymously

No one, not even the original host, is publicly identified by IP address, making it much harder for ISP's to Correlate who's sharing content, or for it to be directly traced to you.

### It maintains continuity

There isn't any risk of downloading a file that looks identical but is internally different, the CID will always be the layer of truth. If a host goes down and you still need to access content, the CID will always be consistent.

This means if content is removed from the network if anyone with the original file chooses to reupload it, it will return with it's original address. The Pandoria chunking algorithm is deterministic

## What are it's weaknesses (as of this moment)

Because the Pandoria Archive will be in it's infancy, it won't be the fastest for large files. It is capped at 8GiB as of this moment because 8GiB is the largest a file should ever be at this early infancy of the network and it is still practically infeasible.

**The Pandoria Archive is primarilly going to be best suited for text files, PDF's, and image files at this stage, because they are lightweight and won't be too bottlenecked by the I2P network.**

This is subject to change in the future potentially as the I2P network and Pandoria evolves (I personally hope to reach sound and audio eventually maybe even multi gigabyte files one day), but it's not feasible at the current moment. However, despite these limitations given the current wave of censorship that has flooded the internet recently with many long time archives being attacked, I believe this is a potential starting point for something more.
