FROM golang:1.25-alpine AS build

WORKDIR /go/src/github.com/edwin-Marrima/overlayfs-and-initramfs-in-firecracker/init
COPY init .

RUN go build --tags netgo --ldflags '-s -w -extldflags "-lm -lstdc++ -static"' -o init init.go

FROM alpine:3.20

RUN apk add --no-cache curl ca-certificates htop

COPY --from=build /go/src/github.com/edwin-Marrima/overlayfs-and-initramfs-in-firecracker/init/init /init