# go-taskrunner

Parallel task runner in Go.

## Install

```bash
go install github.com/bossmanfm/go-taskrunner@latest
```

## Usage

Create a `tasks.txt`:
```
build: go build -o myapp
test: go test ./...
lint: golangci-lint run
```

Run:
```bash
go-taskrunner tasks.txt
```

## License

MIT
