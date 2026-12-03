ARG GO_VERSION=1.27.4

FROM golang:${GO_VERSION}-alpine AS build

WORKDIR /src

COPY . .

RUN CGO_ENABLED=0 go build \
    -trimpath \
    -ldflags="-s -w" \
    -o /server \
    .

FROM scratch

COPY --from=build /server /server

USER 65532:65532
ENTRYPOINT [ "/server" ]
