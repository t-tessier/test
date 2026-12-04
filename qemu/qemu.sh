#!/bin/bash

# colors
CYAN="\e[36m"
YELLOW="\e[93m"
GREEN="\e[92m"
RED="\e[91m"
MAGENTA="\e[95m"
ENDCOLOR="\e[0m"

# enum
KERNEL_URL="https://cloud-images.ubuntu.com/releases/jammy/release/unpacked/ubuntu-22.04-server-cloudimg-amd64-vmlinuz-generic"

# create the workspace
echo -e "${ENDCOLOR}Create workspace"
WORKDIR=$(mktemp -d "$PWD/qemu_test.XXXXXX")

# download the kernel
echo -e "${CYAN}Download the kernel"
if ! curl -fL -o "$WORKDIR/vmlinuz" "$KERNEL_URL"; then
    echo -e "${RED}Failed to download the kernel.${ENDCOLOR}" >&2
    exit 1
fi

# create the hello world code
echo -e "${YELLOW}Create the code and her compilation"
echo '#include <stdio.h>
#include <unistd.h>
#include <sys/reboot.h>

int main()
{
    printf("\n hello world \n");
    
    sleep(5);
    reboot(RB_POWER_OFF);
}' > "$WORKDIR/init.c"

# compilation of code
mkdir -p "$WORKDIR/init"
gcc -static -o "$WORKDIR/init/init" "$WORKDIR/init.c"

# convert code to cpio
echo -e "${GREEN}Convertion to cpio file"
cd "$WORKDIR/init"
echo init | cpio --create --format=newc --file="$WORKDIR/initrd.img"

# run qemu
echo -e "${MAGENTA}Run qemu"
qemu-system-x86_64 -kernel "$WORKDIR/vmlinuz" -initrd "$WORKDIR/initrd.img" \
	-m 256 -nographic -no-reboot -append "console=ttyS0 quiet"

# delete workspace
echo -e "${ENDCOLOR}Delete workspace"
rm -rf "$WORKDIR"

echo -e "${RED}END script"
