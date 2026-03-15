go-linq

因为go没有泛型方法，所以基本使用了顶层函数。

使用示例：

```go
en := linq.Range(0, 10).Where(func(i int) bool { return i%2 == 0 })
result := linq.Select(en, func(i int) int { return i * i }).ToSlice()
// result: [0 4 16 36 64]
```
