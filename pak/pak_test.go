package pak

import (
	"bytes"
	"io/ioutil"
	"os"
	"path/filepath"
	"testing"
)

func TestCreateAndOpen(t *testing.T) {
	tmpDir, err := ioutil.TempDir("", "paktest")
	if err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(tmpDir)

	files := map[string]string{
		"test1.txt": filepath.Join(tmpDir, "src1.txt"),
		"test2.txt": filepath.Join(tmpDir, "src2.txt"),
		"sub/test3.txt": filepath.Join(tmpDir, "src3.txt"),
	}

	contents := map[string][]byte{
		"test1.txt": []byte("hello world"),
		"test2.txt": []byte("quake pak format"),
		"sub/test3.txt": []byte("nested file"),
	}

	for name, path := range files {
		if err := ioutil.WriteFile(path, contents[name], 0644); err != nil {
			t.Fatal(err)
		}
	}

	pakPath := filepath.Join(tmpDir, "test.pak")
	if err := Create(pakPath, files); err != nil {
		t.Fatal(err)
	}

	archive, err := Open(pakPath)
	if err != nil {
		t.Fatal(err)
	}
	defer archive.Close()

	if len(archive.Entries) != len(files) {
		t.Errorf("expected %d entries, got %d", len(files), len(archive.Entries))
	}

	for _, entry := range archive.Entries {
		expectedContent, ok := contents[entry.Name]
		if !ok {
			t.Errorf("unexpected entry in pak: %s", entry.Name)
			continue
		}

		if entry.Size != uint32(len(expectedContent)) {
			t.Errorf("expected size %d for %s, got %d", len(expectedContent), entry.Name, entry.Size)
		}

		var buf bytes.Buffer
		if err := archive.Extract(entry, &buf); err != nil {
			t.Errorf("error extracting %s: %v", entry.Name, err)
			continue
		}

		if !bytes.Equal(buf.Bytes(), expectedContent) {
			t.Errorf("content mismatch for %s", entry.Name)
		}
	}
}

func TestInvalidMagic(t *testing.T) {
	tmpFile, err := ioutil.TempFile("", "invalid.pak")
	if err != nil {
		t.Fatal(err)
	}
	defer os.Remove(tmpFile.Name())

	tmpFile.Write([]byte("NOTAPAK"))
	tmpFile.Close()

	_, err = Open(tmpFile.Name())
	if err != ErrInvalidFormat {
		t.Errorf("expected ErrInvalidFormat, got %v", err)
	}
}
