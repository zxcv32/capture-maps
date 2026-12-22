FROM node:24-alpine AS ui
WORKDIR /ui
COPY ui/package.json ui/package-lock.json ./
RUN npm ci --no-audit --no-fund
COPY ui/ ./
RUN npm run build

FROM golang:1.27-alpine AS build
WORKDIR /app/
COPY go.mod .
COPY go.sum .
RUN go mod download
COPY cmd/ cmd
COPY internal/ internal
COPY pkg/ pkg
RUN CGO_ENABLED=0 GOOS=linux go build -installsuffix cgo -tags=nomsgpack -a -o bin/capturemapsapi cmd/capturemapsapi/main.go

FROM alpine:3.25
# Base image tags lag behind package fixes, so install the latest ones at build time.
RUN apk upgrade --no-cache
LABEL NAME="capture-maps-api"
RUN adduser -D -u 10001 app
WORKDIR /app
EXPOSE 8090
COPY configs/config.toml.template configs/config.toml
COPY --from=build /app/bin/capturemapsapi ./
COPY --from=ui /ui/build ui
ENV UI_DIR=/app/ui
RUN chown -R app:app /app
USER app
CMD ["./capturemapsapi"]
