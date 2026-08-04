# syntax=docker/dockerfile:1.7

FROM --platform=$BUILDPLATFORM golang:1.24-bookworm AS build

ARG BUILDARCH
ARG TARGETARCH
ARG TARGETOS
ARG UPX_VERSION=5.2.0
# Matches the default in main.go, so a plain `docker build` reports a dev
# build. The container workflow passes the release version on a tag.
ARG VERSION=1.0.0-dev

RUN apt-get update \
    && apt-get install --no-install-recommends -y ca-certificates curl xz-utils \
    && rm -rf /var/lib/apt/lists/* \
    && case "$BUILDARCH" in \
         amd64) upx_sha256="3db5d3294707439db97866feab8d75d800f028f48481a40547411824da4288a1" ;; \
         arm64) upx_sha256="55d48a61e8ffd17152db871c855376cba7f08e830b37799d0947a16dff8ec36c" ;; \
         *) echo "unsupported build architecture: $BUILDARCH" >&2; exit 1 ;; \
       esac \
    && curl --fail --location --show-error --silent \
         "https://github.com/upx/upx/releases/download/v${UPX_VERSION}/upx-${UPX_VERSION}-${BUILDARCH}_linux.tar.xz" \
         --output /tmp/upx.tar.xz \
    && echo "${upx_sha256}  /tmp/upx.tar.xz" | sha256sum --check - \
    && tar --extract --xz --file /tmp/upx.tar.xz --directory /tmp \
    && install "/tmp/upx-${UPX_VERSION}-${BUILDARCH}_linux/upx" /usr/local/bin/upx \
    && rm -rf /tmp/upx*

WORKDIR /src

COPY go.mod go.sum ./
RUN --mount=type=cache,target=/go/pkg/mod go mod download

COPY *.go ./
COPY internal ./internal
# viewer/webui carries the committed web UI build, so no Node.js step is needed.
COPY viewer ./viewer

RUN --mount=type=cache,target=/root/.cache/go-build \
    --mount=type=cache,target=/go/pkg/mod \
    CGO_ENABLED=0 GOOS="$TARGETOS" GOARCH="$TARGETARCH" \
    go build -buildvcs=false -trimpath -ldflags="-s -w -X main.version=${VERSION}" -o /out/localotelviewer . \
    && upx --lzma /out/localotelviewer \
    && upx --test /out/localotelviewer

FROM gcr.io/distroless/static-debian12:nonroot

LABEL org.opencontainers.image.licenses="AGPL-3.0-only OR Apache-2.0"

COPY --from=build --chown=nonroot:nonroot /out/localotelviewer /localotelviewer

EXPOSE 4318
USER nonroot:nonroot
ENTRYPOINT ["/localotelviewer"]
CMD ["serve", "--listen", "0.0.0.0:4318"]
