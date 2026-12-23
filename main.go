package main

import (
	"fmt"
	"os"
	"os/exec"
	"syscall"
)

// docker run image <cmd> <params>

func must(err error) {
	if err != nil {
		panic(err)
	}
}

func run() {
	fmt.Printf("Running %v - %d\n", os.Args[2:], os.Getpid())

	// Program runs itself. For example, we ran "go run main.go run /bin/bash"
	// os.Args      = [main, run, /bin/bash]
	// os.Args[2:]  = [/bin/bash]
	// new command  = /proc/self/exe child /bin/bash

	cmd := exec.Command("/proc/self/exe", append([]string{"child"}, os.Args[2:]...)...)
	cmd.Stdin, cmd.Stdout, cmd.Stderr = os.Stdin, os.Stdout, os.Stderr
	cmd.SysProcAttr = &syscall.SysProcAttr{
		Cloneflags: syscall.CLONE_NEWUTS | syscall.CLONE_NEWPID,
	}
	cmd.Run()
}

func child() {

	// Child is already inside the new namespace and simply renames itself
	fmt.Printf("Running %v - %d\n", os.Args[2:], os.Getpid())
	syscall.Sethostname([]byte("fart-container"))
	syscall.Chroot("/app/rootfs")
	syscall.Chdir("/")
	syscall.Mount("proc", "/proc", "proc", 0, "")

	cmd := exec.Command(os.Args[2], os.Args[3:]...)
	cmd.Stdin, cmd.Stdout, cmd.Stderr = os.Stdin, os.Stdout, os.Stderr
	cmd.Run()
}

func main() {
	switch os.Args[1] {
	case "run":
		run()
	case "child":
		child()
	default:
		panic("usage: go run <command>")
	}
}
