# cgo-ex1

[cgo](https://pkg.go.dev/cmd/cgo) の 実験

```sh
go run .
CGO_ENABLED=1 go run .

# これはコンパイルエラーになる
CGO_ENABLED=0 go run .
```
