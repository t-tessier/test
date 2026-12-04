# Systems Exercises — QEMU & Go Shred

This repository contains two exercises: a shell script that boots a minimal Linux environment in QEMU, and a Go tool that overwrites and deletes files.

## Structure

```text
.
├── qemu/
│   └── qemu.sh
└── Shred/
    ├── go.mod
    ├── shred.go
    └── shred_test.go
```

---

## 1. QEMU Bootable Linux Image (`qemu/qemu.sh`)

### What it does
Downloads a pre-built AMD64 Ubuntu 22.04 kernel, compiles a minimal static C `init` binary, packs it into a `cpio` initramfs, and boots it in QEMU without a login prompt. After startup, the VM prints `hello world`, waits 5 seconds, powers off automatically, and deletes all temporary files created in the working directory.

### Prerequisites
* `curl`
* `gcc` (`build-essential`)
* `cpio`
* `qemu-system-x86`

### How to run
```bash
cd qemu
chmod +x qemu.sh
./qemu.sh
```

---

## 2. Shred Tool in Go (`Shred/`)

### What it does
Implements `Shred(path)`, which checks that the target is a regular file (rejecting directories and symbolic links), overwrites its contents 3 times with random data (`crypto/rand`), flushes each pass to disk, and deletes the file.

### Prerequisites
* Go (version >= 1.16)

### How to run
```bash
cd Shred
go run shred.go <path_to_file>
```

### Run unit tests
```bash
cd Shred
go test -v -cover ./...
```
