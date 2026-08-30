# docker build -t ttsu-sync-server .

FROM golang:1.25-alpine AS builder

WORKDIR /src

COPY go.mod go.sum ./
RUN go mod download

COPY . .

# CGO_ENABLED=0 forces the pure-Go sqlite driver (modernc.org/sqlite) instead
# of the cgo one, which is required for a statically linked scratch image.
RUN CGO_ENABLED=0 GOOS=linux go build \
    -ldflags "-s -w" \
    -tags "netgo osusergo" \
    -o /out/main.o \
    ./main.go

# scratch has no shell, so create/own the data dir here instead of chown-ing at runtime.
RUN mkdir -p /out/data && chown 65532:65532 /out/data

FROM scratch

ENV TTSU_STORAGE_FOLDER=/data/books
ENV TTSU_TEMP_FOLDER=/data/tmp

WORKDIR /data

COPY --from=builder /out/main.o /main.o
COPY --from=builder --chown=65532:65532 /out/data /data

USER 65532:65532

EXPOSE 8080
VOLUME ["/data"]

ENTRYPOINT ["/main.o"]
