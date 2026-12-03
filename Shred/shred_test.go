package main

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
)

func TestShredTextFile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "secret.txt")

	err := os.WriteFile(path, []byte("confidential text"), 0600)
	if err != nil {
		t.Fatal(err)
	}

	err = Shred(path)
	if err != nil {
		t.Fatal("Shred failed:", err)
	}

	_, err = os.Lstat(path)
	if !os.IsNotExist(err) {
		t.Fatal("file should be deleted")
	}
}

func TestShredBinaryFile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "binary.bin")
	data := []byte{0x00, 0xFF, 0x7F, 0x80, 0x00, 0xAB, 0xCD}

	err := os.WriteFile(path, data, 0600)
	if err != nil {
		t.Fatal(err)
	}

	err = Shred(path)
	if err != nil {
		t.Fatal("Shred failed on binary file:", err)
	}

	_, err = os.Lstat(path)
	if !os.IsNotExist(err) {
		t.Fatal("binary file should be deleted")
	}
}

func TestShredEmptyFile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "empty.txt")

	err := os.WriteFile(path, []byte{}, 0600)
	if err != nil {
		t.Fatal(err)
	}

	err = Shred(path)
	if err != nil {
		t.Fatal("Shred failed on empty file:", err)
	}

	_, err = os.Lstat(path)
	if !os.IsNotExist(err) {
		t.Fatal("empty file should be deleted")
	}
}

func TestWriteFileOverwrites(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "overwrite.txt")
	original := []byte("confidential secret data that must be overwritten")

	err := os.WriteFile(path, original, 0600)
	if err != nil {
		t.Fatal(err)
	}

	err = writeFile(path)
	if err != nil {
		t.Fatal("writeFile failed:", err)
	}

	newData, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}

	if len(newData) != len(original) {
		t.Fatal("file size should not change")
	}

	if bytes.Equal(newData, original) {
		t.Fatal("file content was not overwritten")
	}
}

func TestShredNonExistentFile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "does_not_exist.txt")

	err := Shred(path)
	if err == nil {
		t.Fatal("expected an error for a non-existent file")
	}
}

func TestShredDirectory(t *testing.T) {
	dir := t.TempDir()

	err := Shred(dir)
	if err == nil {
		t.Fatal("expected an error for a directory")
	}

	_, err = os.Stat(dir)
	if err != nil {
		t.Fatal("directory should still exist")
	}
}

func TestShredSymlink(t *testing.T) {
	dir := t.TempDir()
	target := filepath.Join(dir, "target.txt")
	link := filepath.Join(dir, "link.txt")
	original := []byte("do not modify this file")

	err := os.WriteFile(target, original, 0600)
	if err != nil {
		t.Fatal(err)
	}

	err = os.Symlink(target, link)
	if err != nil {
		t.Fatal(err)
	}

	err = Shred(link)
	if err == nil {
		t.Fatal("expected an error for a symlink")
	}

	_, err = os.Lstat(link)
	if err != nil {
		t.Fatal("symlink should still exist")
	}

	data, err := os.ReadFile(target)
	if err != nil {
		t.Fatal("target file should still exist")
	}

	if !bytes.Equal(data, original) {
		t.Fatal("target file content should not change")
	}
}
