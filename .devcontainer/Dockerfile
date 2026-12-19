FROM qmcgaw/godevcontainer:v0.23.0-debian

# Use the same Go toolchain for the client and the tools. The base image may ship
# an older Go version.
ENV GOTOOLCHAIN=go1.27.4

RUN go install golang.org/x/tools/gopls@v0.24.0 && \
    go install github.com/cweill/gotests/...@v1.9.0 && \
    go install github.com/golangci/golangci-lint/v2/cmd/golangci-lint@v2.15.0 && \
    go install mvdan.cc/gofumpt@v0.12.0 && \
    go install golang.org/x/tools/cmd/goimports@v0.52.0

# Copy the entrypoint script into the image, executable. The base image runs
# as the non-root "user", so a later chmod on this root-owned file would fail.
COPY --chmod=755 .devcontainer/entrypoint.sh /usr/local/bin/entrypoint.sh

ENTRYPOINT ["/usr/local/bin/entrypoint.sh"]

CMD ["sleep", "infinity"]
