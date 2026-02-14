# 단계 1: 빌드 환경
FROM golang:1.22 AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN cd ./cmd && go build -o /app/external-ethereum-watcher


FROM gcr.io/distroless/base-debian12

WORKDIR /


COPY --from=builder /app/external-ethereum-watcher /

EXPOSE 8081

ENTRYPOINT ["/external-ethereum-watcher"]
