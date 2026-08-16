# idempokey

幂等键登记簿。Remember 第一次返回 false，TTL 内再次调用返回 true。

```go
b, _ := idempokey.New(time.Minute)
seen, _ := b.Remember("order-1")
```

演示命令：

```bash
go run ./cmd/idempokey
```
