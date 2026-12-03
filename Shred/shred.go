package main

import (
	"crypto/rand"
	"fmt"
	"io"
	"os"
)

func verifyPath(path string) error {
	info, err := os.Lstat(path)
	if err != nil {
		return err
	}

	if !info.Mode().IsRegular() { // if the link is symbolic
		return fmt.Errorf("%s is not a regular file", path)
	}

	return nil
}

func writeFile(path string) error {
	file, err := os.OpenFile(path, os.O_WRONLY, 0)
	if err != nil {
		return err
	}

	defer file.Close() // close if retrun in loop

	info, err := file.Stat() // if size change after VerifyPath
	if err != nil {
		return err
	}
	size := info.Size()

	for idx := 0; idx < 3; idx++ {
		_, err = file.Seek(0, io.SeekStart)
		if err != nil {
			return err
		}

		_, err = io.CopyN(file, rand.Reader, size) // change data
		if err != nil {
			return err
		}

		err = file.Sync() // force the change of file
		if err != nil {
			return err
		}
	}

	return file.Close() // return error
}

func Shred(path string) error {
	err := verifyPath(path)
	if err != nil {
		return err
	}

	err = writeFile(path)
	if err != nil {
		return err
	}

	return os.Remove(path)
}

func main() {
	if len(os.Args) != 2 {
		fmt.Fprintf(os.Stderr, "usage: %s <path_to_file>\n", os.Args[0])
		os.Exit(2)
	}

	err := Shred(os.Args[1])
	if err != nil {
		fmt.Fprintln(os.Stderr, "shred error:", err)
		os.Exit(1)
	}
}
