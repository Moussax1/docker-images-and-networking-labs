FROM golang:1.22 AS builder
WORKDIR /src
COPY main.go .
RUN CGO_ENABLED=0 go build -o /hello main.go

FROM scratch
COPY --from=builder /hello /hello
EXPOSE 8080
CMD ["/hello"]
