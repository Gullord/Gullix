# Docker node

The image runs the headless node, not the website or the desktop application.
Build from the core directory with Docker Buildx:

```sh
docker buildx build --platform linux/amd64,linux/arm64 -t gullix-local:0.5.0 .
```

Set `IMAGE` to a published multi-architecture image reference, including its
registry, namespace, repository and tag. Use a tag that matches the release
you want to install.

Create a persistent volume and initialize the device once:

```sh
docker volume create gullix-data
docker run --rm -v gullix-data:/data --entrypoint gullix-init "$IMAGE" --dir /data --name Gullix-Docker
docker run -d --name gullix --restart unless-stopped -p 5502:5502/udp -v gullix-data:/data "$IMAGE"
```

The image runs as UID 10001 and does not enable TUN or privileged mode. Keep
the volume private: it contains the device identity and control key. The
control endpoint remains inside the container and is not published to the host.
Changing the configured UDP listen port also requires changing the port mapping.
