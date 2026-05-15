package pak

import (
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
)

const (
	HeaderSize    = 12
	EntrySize     = 64
	Magic         = "PACK"
	MaxNameLength = 56
)

var (
	ErrInvalidFormat = errors.New("invalid PAK format")
)

type Entry struct {
	Name   string
	Offset uint32
	Size   uint32
}

type Archive struct {
	file    *os.File
	Entries []Entry
}

func Open(path string) (*Archive, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}

	var magic [4]byte
	if err := binary.Read(f, binary.LittleEndian, &magic); err != nil {
		f.Close()
		return nil, err
	}

	if string(magic[:]) != Magic {
		f.Close()
		return nil, ErrInvalidFormat
	}

	var tableOffset uint32
	if err := binary.Read(f, binary.LittleEndian, &tableOffset); err != nil {
		f.Close()
		return nil, err
	}

	var tableSize uint32
	if err := binary.Read(f, binary.LittleEndian, &tableSize); err != nil {
		f.Close()
		return nil, err
	}

	if tableSize%EntrySize != 0 {
		f.Close()
		return nil, ErrInvalidFormat
	}

	numEntries := tableSize / EntrySize
	entries := make([]Entry, numEntries)

	if _, err := f.Seek(int64(tableOffset), io.SeekStart); err != nil {
		f.Close()
		return nil, err
	}

	for i := uint32(0); i < numEntries; i++ {
		var nameBuf [MaxNameLength]byte
		if err := binary.Read(f, binary.LittleEndian, &nameBuf); err != nil {
			f.Close()
			return nil, err
		}

		var offset uint32
		if err := binary.Read(f, binary.LittleEndian, &offset); err != nil {
			f.Close()
			return nil, err
		}

		var size uint32
		if err := binary.Read(f, binary.LittleEndian, &size); err != nil {
			f.Close()
			return nil, err
		}

		// Convert name buffer to string and trim null bytes
		name := string(nameBuf[:])
		if idx := strings.Index(name, "\x00"); idx != -1 {
			name = name[:idx]
		}

		entries[i] = Entry{
			Name:   name,
			Offset: offset,
			Size:   size,
		}
	}

	return &Archive{
		file:    f,
		Entries: entries,
	}, nil
}

func (a *Archive) Close() error {
	return a.file.Close()
}

func (a *Archive) Extract(entry Entry, writer io.Writer) error {
	if _, err := a.file.Seek(int64(entry.Offset), io.SeekStart); err != nil {
		return err
	}

	_, err := io.CopyN(writer, a.file, int64(entry.Size))
	return err
}

func (a *Archive) ExtractToFile(entry Entry, destPath string) error {
	f, err := os.Create(destPath)
	if err != nil {
		return err
	}
	defer f.Close()

	return a.Extract(entry, f)
}

func Create(path string, files map[string]string) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()

	// Write placeholder header
	if _, err := f.Write(make([]byte, HeaderSize)); err != nil {
		return err
	}

	entries := make([]Entry, 0, len(files))
	currentOffset := uint32(HeaderSize)

	for name, srcPath := range files {
		srcFile, err := os.Open(srcPath)
		if err != nil {
			return fmt.Errorf("error opening source file %s: %w", srcPath, err)
		}

		info, err := srcFile.Stat()
		if err != nil {
			srcFile.Close()
			return err
		}

		size := uint32(info.Size())
		if _, err := io.Copy(f, srcFile); err != nil {
			srcFile.Close()
			return err
		}
		srcFile.Close()

		entries = append(entries, Entry{
			Name:   name,
			Offset: currentOffset,
			Size:   size,
		})
		currentOffset += size
	}

	tableOffset := currentOffset
	tableSize := uint32(len(entries) * EntrySize)

	// Write directory table
	for _, entry := range entries {
		var nameBuf [MaxNameLength]byte
		copy(nameBuf[:], entry.Name)
		if err := binary.Write(f, binary.LittleEndian, nameBuf); err != nil {
			return err
		}
		if err := binary.Write(f, binary.LittleEndian, entry.Offset); err != nil {
			return err
		}
		if err := binary.Write(f, binary.LittleEndian, entry.Size); err != nil {
			return err
		}
	}

	// Update header
	if _, err := f.Seek(0, io.SeekStart); err != nil {
		return err
	}

	if _, err := f.Write([]byte(Magic)); err != nil {
		return err
	}
	if err := binary.Write(f, binary.LittleEndian, tableOffset); err != nil {
		return err
	}
	if err := binary.Write(f, binary.LittleEndian, tableSize); err != nil {
		return err
	}

	return nil
}
