#!/bin/bash
INITRAMFS_SRC_DIR="initramfs"
INITRAMFS_WORK_DIR="/tmp/initramfs"
OUT_FILE="initramfs.cpio.gz"


# Create directories
for dir in bin dev etc home mnt proc sys usr; do
    mkdir -p ${INITRAMFS_WORK_DIR}/$dir
done

cp busybox ${INITRAMFS_WORK_DIR}/bin/busybox
cp initramfs-script.sh ${INITRAMFS_WORK_DIR}/init
ls $INITRAMFS_WORK_DIR
chmod +x ${INITRAMFS_WORK_DIR}/init

# Create initramfs image
pushd ${INITRAMFS_WORK_DIR} > /dev/null
find . -print0 | cpio --null --create --verbose --format=newc > /tmp/initrd.cpio
popd > /dev/null

mv /tmp/initrd.cpio initrd.cpio
chmod +x initrd.cpio
rm -rf /tmp/initrd.cpio
rm -rf ${INITRAMFS_WORK_DIR}