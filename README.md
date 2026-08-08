# go-csv2json

这种边角活儿天天干，写一次工具省下往后所有时间。

把 CSV 转成 JSON 数组，每行一条记录，首行作为字段名。

```powershell
echo "name,age`nAlice,30`nBob,25" | go run .
go run . -i data.csv -o data.json
go run . -i data.csv -compact
```

输入首行带 UTF-8 BOM 时会自动去掉，不会污染字段名。

参数：

- `-i` 输入 CSV 文件（默认读标准输入）
- `-o` 输出 JSON 文件（默认写标准输出）
- `-compact` 紧凑单行输出，默认带缩进
