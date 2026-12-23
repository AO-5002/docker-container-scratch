# Mini container runtime in Go

A tiny version of `docker run`, built to learn how containers work under the hood. It starts a program with its own hostname, process IDs, and filesystem.

```
$ go run main.go run /bin/sh
/ # hostname
fart-container
/ # ps
PID   USER     TIME  COMMAND
    1 root      0:00 /proc/self/exe child /bin/sh
    7 root      0:00 /bin/sh
    9 root      0:00 ps
```

## How it works

1. `run` starts a second copy of the program (`/proc/self/exe child ...`) in new namespaces.
2. `child`, now inside those namespaces, sets the hostname.
3. `chroot` makes a folder of Alpine's files the container's `/`.
4. `/proc` is mounted so `ps` shows only the container's processes.
5. `child` starts the command you asked for.

| Isolated | Using |
|---|---|
| Hostname | `CLONE_NEWUTS` |
| Process IDs | `CLONE_NEWPID` |
| Mounts | `CLONE_NEWNS` |
| Files | `chroot` + Alpine root filesystem |

## Running it

Namespaces are a Linux feature, so on macOS this runs inside a Linux container. You need Docker.

**1. Get Alpine's files** (from the project folder):

```bash
mkdir rootfs
docker export $(docker create alpine) | tar -x -C rootfs
```

**2. Open a Linux shell with Go installed:**

```bash
docker run --rm -it --privileged -v "$PWD":/app -w /app golang bash
```

**3. Start a container:**

```bash
go run main.go run /bin/sh
```

Use `/bin/sh`, not `/bin/bash`, because Alpine doesn't include bash.

The root filesystem path is hardcoded to `/app/rootfs`, which matches the `-v` mount above.

## Limitations

This is a learning project, not a safe sandbox.

- No CPU or memory limits (cgroups)
- Shares the host's network
- Uses `chroot` instead of the safer `pivot_root`

## Resources

- [Containers From Scratch, Liz Rice](https://www.youtube.com/watch?v=8fi7uSYlOdc)
