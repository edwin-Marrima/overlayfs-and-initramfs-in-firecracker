## firecracker overlayfs and initramfs lab

While working on microVM provisioning for a personal project, I began 
exploring ways to optimize resource usage. One of my main concerns was 
reducing disk consumption. 
OverlayFS has proven to be highly efficient for this purpose, as demonstrated by its 
widespread use in Docker.

This led me to explore how the same approach could be applied to microVMs. 
In this tutorial, I’ll provide a step-by-step guide on configuring Firecracker 
to run a microVM using an OverlayFS-based root filesystem, along with an 
initramfs setup.

## Pre-reqs

* A bare-metal Linux host - [where can you get bare metal?](https://github.com/alexellis/awesome-baremetal#bare-metal-cloud)
* Docker installed

Browse:

* [Go init process](/init/init.go)
* [Makefile](/Makefile)
* [boot.sh](/boot.sh) - commands to start MicroVM
* [setup-networking.sh](./setup-networking.sh) - configure a tap adapter, IP forwarding and IP masquerading
* [Dockerfile](/Dockerfile) - for building the root filesystem
* [create-initramfs.sh](./create-initramfs.sh) - for creating initramfs image
* [initramfs-script.sh](./initramfs-script.sh) - initial RAM Disk script responsible for mounting root filesystem


## Usage

Download and install [Firecracker](https://github.com/firecracker-microvm/firecracker/releases) to `/usr/local/bin/`

Or, alternatively, [Arkade](https://arkade.dev) can do this for you with:

```
curl -SLs https://get.arkade.dev | sudo sh
sudo arkade system install firecracker
```

Edit the `IFNAME` in `setup-networking.sh` to match your host's network interface.

Then run the script to create the ftap0 device, and to setup IP masquerading with iptables:

```bash
./setup-networking.sh
```

Download the quickstart Kernel:

```
make kernel
```

Check the Kernel is the correct architecture:

```bash
file ./vmlinux
```
If you don't have the `file` utility, you can add it with `sudo apt install -qy file`

Make the init process binary, and package it into a container, extract the container into a rootfs image:

```bash
make all
```

In one terminal, start firecracker:

```bash
make start
```

In another, instruct it to boot the rootsfs and Kernel:

```bash
make boot
```

Play around in the first terminal and explore the filesystem:

```bash
# validate filesystem
df -hT 
# configure network
free -m
cat /proc/cpuinfo
ip addr
ip route

ping -c1 1.1.1.1

echo "nameserver 1.1.1.1" > /etc/resolv.conf
ping -c 4 google.com

apk add --no-cache curl

curl -i https://inlets.dev


```
