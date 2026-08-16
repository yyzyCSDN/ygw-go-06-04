# Docker verification

The container keeps the full Go toolchain for provider response interpretation, delivery tracking, retry scheduling, signed webhook ingestion, and status reporting.

```bash
./build_benzhi_docker.sh ygw-go-06-04:amd64 linux/amd64
./build_benzhi_docker.sh ygw-go-06-04:arm64 linux/arm64
docker run --rm -it ygw-go-06-04:amd64
go test ./...
go build ./...
go vet ./...
go run ./cmd/mail-demo
```
