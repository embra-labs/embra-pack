# The BuildKit frontend image. release.yml builds the binaries first, so this only packs them.
FROM alpine:3.23
ARG TARGETARCH
COPY dist/embra-pack-$TARGETARCH /embra-pack
ENTRYPOINT ["/embra-pack", "frontend"]
