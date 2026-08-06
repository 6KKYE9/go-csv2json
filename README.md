# go-csv2json

把 CSV 转成 JSON 数组（每行一个对象，首行为字段名）。标准库实现，零依赖。

```powershell
echo "name,age`nAlice,30`nBob,25" | go run .
go run . -i data.csv -o data.json
go run . -i data.csv -compact     # 紧凑单行输出
```

参数：

- `-i` 输入 CSV 文件（默认 stdin）
- `-o` 输出 JSON 文件（默认 stdout）
- `-compact` 紧凑输出，不带缩进（默认带 2 空格缩进）

```powershell
go build ./...
```
