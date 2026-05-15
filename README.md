# gopak

`gopak` is a command-line utility and Go library for working with Quake PAK archives. It allows you to list, extract, and create `.PAK` files used by Quake and many other games based on the Quake engine.

## Features

*   **List:** View the contents of a PAK archive, including file names, offsets, and sizes.
*   **Extract:** Unpack all files from a PAK archive into a specified directory, preserving the original directory structure.
*   **Create:** Pack a directory and all its contents into a new PAK archive.

## Installation

To build and install the tool, you need to have Go installed. Then, you can run:

```sh
go build -o gopak main.go
```

## Usage

The `gopak` CLI supports three main subcommands: `list`, `extract`, and `create`.

### List contents of a PAK file

```sh
gopak list <pak-file>
```
**Example:** `gopak list samples/BABEL.PAK`

### Extract a PAK file

```sh
gopak extract <pak-file> <destination-dir>
```
**Example:** `gopak extract samples/BABEL.PAK ./output_folder`

### Create a new PAK files

```sh
gopak create <new-pak-file> <source-dir>
```
**Example:** `gopak create mymod.pak ./my_mod_files`

## Using as a Library

You can also use the `github.com/sourcekris/gopak/pak` package in your own Go projects to read and write PAK files programmatically.

```go
package main

import (
	"fmt"
	"log"

	"github.com/sourcekris/gopak/pak"
)

func main() {
	// Open an archive
	archive, err := pak.Open("samples/BABEL.PAK")
	if err != nil {
		log.Fatal(err)
	}
	defer archive.Close()

	// List entries
	for _, entry := range archive.Entries {
		fmt.Println(entry.Name)
	}
}
```

## Format Details

The Quake PAK format is very simple:
1.  **Header (12 bytes):**
    *   Magic string `"PACK"` (4 bytes)
    *   Directory offset (4 bytes, little-endian uint32)
    *   Directory size (4 bytes, little-endian uint32)
2.  **File Data:** Raw bytes of the files concatenated together.
3.  **Directory Table:** An array of 64-byte entries located at the "Directory offset".
    *   Filename (56 bytes, null-terminated string)
    *   File offset (4 bytes, little-endian uint32)
    *   File length (4 bytes, little-endian uint32)

## More Details and Samples

Head over to http://fileformats.archiveteam.org/wiki/Quake_PAK for more information and links to PAK samples.