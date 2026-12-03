# Gullix TUI in Docker

Build from the core directory with Docker Buildx. A registry build can include
both `linux/amd64` and `linux/arm64`.

```sh
docker buildx build --load -t gullix-local:0.7.5 .
```

Set `IMAGE` to the TUI image built locally or a published image reference.
Create a named volume and initialize the device once.

```sh
docker volume create gullix-data
docker run --rm -v gullix-data:/data "$IMAGE" --init Gullix-Docker
docker run --rm -it --name gullix -p 5502:5502/udp -v gullix-data:/data "$IMAGE"
```

Type `:start` and press Enter to start the core. Enable **Start core with
terminal** in Settings to start it on subsequent runs. Press `q` to exit the
terminal and stop the core it started. To run in the background with a terminal,
use `-dit` in place of `--rm -it` and reconnect with `docker attach gullix`.
Detach with Ctrl-P followed by Ctrl-Q, or stop it with `docker stop gullix`.

The image runs as UID 10001. Keep the volume private because it stores the
identity and control key. The control endpoint remains on loopback inside the
container. Publish only the configured UDP listen port. TUN requires a separate
setup with a network device and permissions outside this image's default mode.

An existing volume from the headless image can be mounted into the TUI image.
Stop the old container before mounting the volume and skip `--init` when it
already contains an identity. Headless services can select the core explicitly.

```sh
docker run -d --name gullix -p 5502:5502/udp -v gullix-data:/data \
  --entrypoint gullix-core "$IMAGE" --data-dir /data --no-pause
```
