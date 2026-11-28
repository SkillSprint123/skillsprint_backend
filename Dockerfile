FROM golang:1.27.4-alpine3.24 AS build

WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY main.go ./
COPY internal ./internal
RUN CGO_ENABLED=0 go build -trimpath -o /out/skillsprint .

FROM alpine:3.24

RUN apk add --no-cache ca-certificates tzdata
WORKDIR /app
COPY --from=build /out/skillsprint /usr/local/bin/skillsprint

ENV HTTP_ADDR=0.0.0.0:8080 \
    GIN_MODE=release
EXPOSE 8080
USER 65532:65532
HEALTHCHECK --interval=10s --timeout=4s --start-period=30s \
    CMD ["wget", "-q", "-O", "/dev/null", "http://127.0.0.1:8080/health"]
ENTRYPOINT ["skillsprint"]
