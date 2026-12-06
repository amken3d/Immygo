# The ImmyGo MCP server (`immygo mcp`) as a container image, for the MCP
# Registry and MCP directories. It answers from what is built into it: the
# ui API index, the ImmyGo skill and the docs pages. It needs no network,
# files or settings. Speaks MCP over stdio:
#
#   docker run -i --rm ghcr.io/amken3d/immygo:<version>
#
# .github/workflows/mcp-image.yml builds and publishes it for each release.
FROM golang:1.26-bookworm AS build
WORKDIR /src
COPY . .
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /immygo ./cmd/immygo

# purego (the ai package's local-model provider loads C libraries with it)
# links the binary dynamically even with CGO_ENABLED=0, so the image needs
# glibc's loader: distroless base, not scratch.
FROM gcr.io/distroless/base-debian12:nonroot
LABEL io.modelcontextprotocol.server.name="io.github.amken3d/immygo"
LABEL org.opencontainers.image.source="https://github.com/amken3d/immygo"
LABEL org.opencontainers.image.description="ImmyGo MCP server: the ui API index and docs search, over stdio"
LABEL org.opencontainers.image.licenses="MIT"
COPY --from=build /immygo /immygo
ENTRYPOINT ["/immygo", "mcp"]
