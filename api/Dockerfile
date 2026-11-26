# Foreign7 sync API. Built by CI (docker buildx) and locally (podman build).
#
# The Go build runs on the build machine's own architecture and cross-compiles for the target,
# so multi-arch images need no emulation.

FROM --platform=$BUILDPLATFORM docker.io/library/golang:1.27-trixie AS build
# Lets `make clean` remove the intermediate build image podman keeps around.
LABEL foreign7.stage=build
ARG TARGETOS
ARG TARGETARCH
ARG VERSION=dev

WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=$TARGETOS GOARCH=$TARGETARCH \
    go build -trimpath -ldflags "-s -w -X main.version=${VERSION}" \
    -o /out/foreign7-api ./cmd/foreign7-api

FROM scratch
LABEL org.opencontainers.image.title="foreign7-api" \
      org.opencontainers.image.description="Foreign7 word-list sync API" \
      org.opencontainers.image.source="https://github.com/ichbinbekir/foreign7" \
      org.opencontainers.image.licenses="MIT"
# CA certificates for TLS connections to a managed PostgreSQL.
COPY --from=build /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/
COPY --from=build /out/foreign7-api /foreign7-api
USER 65532:65532
EXPOSE 8080
ENTRYPOINT ["/foreign7-api"]
CMD ["serve"]
