package main

import (
	"fmt"
	"log"
	"os"
	"os/exec"

	"golang.org/x/sys/unix"
)

const paths = "PATH=/usr/local/bin:/usr/local/sbin:/usr/bin:/usr/sbin:/bin:/sbin"

// kernel init script
func main() {
	fmt.Println("starting kernel boot")

	mount("/proc", "proc", 0)
	mount("/dev/pts", "devpts", 0)
	mount("/dev/mqueue", "mqueue", 0)
	mount("/dev/shm", "tmpfs", 0)
	mount("/sys", "sysfs", 0)
	mount("/sys/fs/cgroup", "cgroup", 0)
	err := setHostname("dev-test")
	if err != nil {
		panic(err)
	}

	cmd := exec.Command("/bin/sh")
	cmd.Env = append(cmd.Env, paths)
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	err = cmd.Start()
	if err != nil {
		panic(fmt.Sprintf("could not start /bin/sh, error: %s", err))
	}

	err = cmd.Wait()
	if err != nil {
		panic(fmt.Sprintf("could not wait for /bin/sh, error: %s", err))
	}
}
func setHostname(hostname string) error {
	cmd := exec.Command("hostname", hostname)
	err := cmd.Run()
	if err != nil {
		return fmt.Errorf("failed setting hostname: %s", err.Error())
	}
	return nil
}
func mount(target, filesystemType string, flags uintptr) {
	if _, err := os.Stat(target); err != nil {
		if os.IsNotExist(err) {
			err := os.MkdirAll(target, 0755)
			if err != nil {
				panic(fmt.Sprintf("failed to create folder '%s'. Caused by: %s", target, err.Error()))
			}
		}
	}
	err := unix.Mount("none", target, filesystemType, flags, "")
	if err != nil {
		log.Printf("%s", fmt.Errorf("error mounting '%s', error: %s", target, err))
	}
}
