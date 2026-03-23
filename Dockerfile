FROM golang:latest AS builder

WORKDIR /app

COPY . .

RUN go build -o main

EXPOSE 8080

CMD ["./main"]
RUN go build -o main .
LABEL maintainers="balbi,mamohsen, ymuhamma, aalsafse"
