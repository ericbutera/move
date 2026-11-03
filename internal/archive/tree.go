package archive

import (
	"context"
	"io/fs"
	"os"
)

// File is one read-only extracted member. It exposes no mutation API.
type File struct {
	Name       string
	Size       int64
	filesystem fs.FS
}

func (file *File) Open() (fs.File, error) { return file.filesystem.Open(file.Name) }

// Tree provides stable lexical file/directory ordering from a completed extraction.
type Tree struct {
	Files       []*File
	Directories []string
	filesystem  fs.FS
	entries     map[string]*File
}

func OpenTree(ctx context.Context, directory string) (*Tree, error) {
	return indexTree(ctx, os.DirFS(directory))
}

func (tree *Tree) Sub(ctx context.Context, directory string) (*Tree, error) {
	filesystem, err := fs.Sub(tree.filesystem, directory)
	if err != nil {
		return nil, err
	}

	return indexTree(ctx, filesystem)
}

func indexTree(ctx context.Context, filesystem fs.FS) (*Tree, error) {
	tree := &Tree{filesystem: filesystem, entries: map[string]*File{}}
	count := 0

	err := fs.WalkDir(filesystem, ".", func(name string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}

		if err := ctx.Err(); err != nil {
			return err
		}

		if name == "." {
			return nil
		}

		count++
		if count > MaxEntries || entry.Type()&fs.ModeSymlink != 0 {
			return Invalid("invalid extracted directory")
		}

		if entry.IsDir() {
			tree.Directories = append(tree.Directories, name)

			return nil
		}

		info, err := entry.Info()
		if err != nil {
			return err
		}

		file := &File{Name: name, Size: info.Size(), filesystem: filesystem}
		tree.Files = append(tree.Files, file)
		tree.entries[name] = file

		return nil
	})
	if err != nil {
		return nil, err
	}

	return tree, nil
}
