# golang 1.27, index digest from the library/golang tag 1.27 on 2026-12-01
FROM golang:1.27@sha256:6c84d962396dfb090cedb41e7ec9e9f979888641bb159a317a2bcb11c4f99bd5 AS build

WORKDIR /src/backend
COPY backend/go.mod backend/go.sum ./
RUN go mod download
COPY backend/ .
COPY tributary.template.yaml /src/tributary.template.yaml
ENV CGO_ENABLED=0
# A debug bundle records this, so a run can be traced to a commit. `.git` is not
# in the build context, so the caller passes the stamp; unset means "dev".
ARG VERSION=dev
RUN go build -trimpath \
    -ldflags="-s -w -X github.com/commoddity/tributary/backend/buildinfo.version=${VERSION}" \
    -o /out/tributary ./cmd/tributary

FROM scratch
COPY --from=build /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/ca-certificates.crt
COPY --from=build /out/tributary /tributary
COPY --from=build /src/tributary.template.yaml /config/tributary.yaml
USER 65532:65532
ENV SSL_CERT_FILE=/etc/ssl/certs/ca-certificates.crt
ENV TRIBUTARY_CONFIG=/config/tributary.yaml
EXPOSE 8080
ENTRYPOINT ["/tributary"]