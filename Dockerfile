FROM node:24-alpine AS ui
WORKDIR /ui
COPY ui/package.json ui/package-lock.json ./
RUN npm ci --no-audit --no-fund
COPY ui/ ./
RUN npm run build

FROM golang:1.27-alpine AS build
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY cmd/ cmd
COPY internal/ internal
COPY pkg/ pkg
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/capturemapsapi ./cmd/capturemapsapi
COPY configs/config.toml.template /out/configs/config.toml
COPY --from=ui /ui/build /out/ui

# No OS in the final image: only the static binary, its files and CA certificates.
FROM scratch
LABEL NAME="capture-maps"
COPY --from=build /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/
# Tiles are written to the working directory, so the app user must own it.
COPY --from=build --chown=10001:10001 /out /app
WORKDIR /app
USER 10001:10001
ENV UI_DIR=/app/ui
EXPOSE 8090
CMD ["./capturemapsapi"]
