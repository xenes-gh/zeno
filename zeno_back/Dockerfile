FROM golang:1.26-alpine AS build

WORKDIR /src

# go.* — чтобы файл собирался и до появления go.sum.
COPY go.* ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/api ./cmd/api

FROM alpine:3.21

# ca-certificates нужны, если сервис пойдёт наружу по HTTPS.
RUN apk add --no-cache ca-certificates \
	&& adduser -D -u 10001 app

COPY --from=build /out/api /usr/local/bin/api

USER app

EXPOSE 8080

HEALTHCHECK --interval=10s --timeout=3s --retries=6 \
	CMD wget -qO- http://127.0.0.1:8080/healthz || exit 1

ENTRYPOINT ["api"]
