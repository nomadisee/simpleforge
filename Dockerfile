FROM golang:1.25-alpine AS builder

WORKDIR /src

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/simpleforge ./cmd/simpleforge


FROM alpine:3.22

RUN adduser -D -H -s /sbin/nologin simpleforge

COPY --from=builder /out/simpleforge /usr/local/bin/simpleforge

USER simpleforge

EXPOSE 8080

ENTRYPOINT ["simpleforge"]
CMD ["serve"]