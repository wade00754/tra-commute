FROM --platform=$BUILDPLATFORM golang:1.26-alpine AS build
WORKDIR /src
COPY go.mod *.go index.html favicon.svg apple-touch-icon.png icon-*.png site.webmanifest ./
ARG TARGETOS TARGETARCH
RUN CGO_ENABLED=0 GOOS=$TARGETOS GOARCH=$TARGETARCH go build -trimpath -ldflags="-s -w" -o /tra-commute .

RUN mkdir -p /data/timetables

FROM scratch
COPY --from=build --chown=65534:65534 /data /data
COPY --from=build /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/
COPY --from=build /tra-commute /app/tra-commute
USER 65534:65534
EXPOSE 8080
ENTRYPOINT ["/app/tra-commute"]
