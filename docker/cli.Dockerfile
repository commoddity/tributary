# golang 1.27, index digest from the library/golang tag 1.27 on 2026-12-01
FROM golang:1.27@sha256:6c84d962396dfb090cedb41e7ec9e9f979888641bb159a317a2bcb11c4f99bd5 AS build

WORKDIR /src/backend
COPY backend/go.mod backend/go.sum ./
RUN go mod download
COPY backend/ .
ENV CGO_ENABLED=0
ARG VERSION=dev
RUN go build -trimpath \
    -ldflags="-s -w -X github.com/commoddity/tributary/backend/buildinfo.version=${VERSION}" \
    -o /out/tributary-cli ./cmd/tributary-cli

FROM scratch
COPY --from=build /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/ca-certificates.crt
COPY --from=build /out/tributary-cli /tributary-cli
USER 65532:65532
ENV SSL_CERT_FILE=/etc/ssl/certs/ca-certificates.crt
ENTRYPOINT ["/tributary-cli"]
