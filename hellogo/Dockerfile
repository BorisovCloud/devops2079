# syntax=docker/dockerfile:1
FROM golang:1.26
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY main.go ./main.go
RUN CGO_ENABLED=0 GOOS=linux go build -o /bin/hello .

FROM scratch
COPY --from=0 /bin/hello /bin/hello
EXPOSE 8080
CMD ["/bin/hello"]
