FROM --platform=$BUILDPLATFORM golang:1.27.0-bookworm AS build
ARG TARGETOS
ARG TARGETARCH
ARG GULLIX_TUI_VERSION
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN mkdir /data && chmod 700 /data && \
    CGO_ENABLED=0 GOOS=$TARGETOS GOARCH=$TARGETARCH go build -trimpath -ldflags='-s -w' -o /out/gullix-core . && \
    CGO_ENABLED=0 GOOS=$TARGETOS GOARCH=$TARGETARCH go build -trimpath -ldflags='-s -w' -o /out/gullix-init ./cmd/init && \
    CGO_ENABLED=0 GOOS=$TARGETOS GOARCH=$TARGETARCH go build -trimpath -ldflags="-s -w ${GULLIX_TUI_VERSION:+-X main.version=$GULLIX_TUI_VERSION}" -o /out/gullix-tui ./cmd

FROM scratch
COPY --from=build /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/ca-certificates.crt
COPY --from=build --chown=10001:10001 /data /data
COPY --from=build /out/ /usr/local/bin/
USER 10001:10001
WORKDIR /data
VOLUME ["/data"]
EXPOSE 5502/udp
ENV TERM=xterm-256color
ENTRYPOINT ["/usr/local/bin/gullix-tui", "--data-dir", "/data"]
