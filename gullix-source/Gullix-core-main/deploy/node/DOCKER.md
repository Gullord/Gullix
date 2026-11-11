# Docker node

The image runs the headless node, not the website or the desktop application.
Build from the core directory with Docker Buildx:

```sh
docker buildx build --platform linux/amd64,linux/arm64 -t gullix-local:0.5.0 .
```

Published multi-architecture image: `2t2t.top/gullix/gullix:0.5.0`.
Use `docker pull 2t2t.top/gullix/gullix:latest` to select your native architecture.
This server registry is read-only. Build your own image under a separate tag.

Create a persistent volume and initialize the device once:

```sh
docker volume create gullix-data
docker run --rm -v gullix-data:/data --entrypoint gullix-init 2t2t.top/gullix/gullix:latest --dir /data --name Gullix-Docker
docker run -d --name gullix --restart unless-stopped -p 5502:5502/udp -v gullix-data:/data 2t2t.top/gullix/gullix:latest
```

The image runs as UID 10001 and does not enable TUN or privileged mode. Keep
the volume private: it contains the device identity and control key. The
control endpoint remains inside the container and is not published to the host.
Changing the configured UDP listen port also requires changing the port mapping.
