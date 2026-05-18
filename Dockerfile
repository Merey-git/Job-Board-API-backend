FROM golang:1.25.0

WORKDIR /app

COPY go.mod go.sum ./

RUN GOTOOLCHAIN=auto go mod download

# Устанавливаем migrate
RUN go install -tags 'postgres' github.com/golang-migrate/migrate/v4/cmd/migrate@latest

COPY . .

RUN GOTOOLCHAIN=auto go build -o main .

CMD ["./main"]