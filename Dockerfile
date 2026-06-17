FROM golang:1.26.4-alpine3.24 AS build

WORKDIR /app

COPY app/server/go.mod app/server/go.sum ./
RUN go mod download

COPY app/server/main.go .
RUN CGO_ENABLED=0 go build -o server .

FROM scratch

COPY --from=build --chmod=0555 /app/server /server

USER 1000:1000

EXPOSE 8080

ENTRYPOINT ["/server"]
