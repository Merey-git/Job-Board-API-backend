FROM golang:1.25.0

WORKDIR /app

COPY go.mod go.sum ./

RUN GOTOOLCHAIN=auto go mod download

COPY . .

RUN GOTOOLCHAIN=auto go build -o notify .

CMD ["./notify"]