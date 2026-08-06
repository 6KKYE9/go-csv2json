// go-csv2json：把 CSV 转为 JSON（标准库实现）。
// 首行作为字段名；支持 -i 输入文件 / -o 输出文件，缺省读 stdin 写 stdout。
package main

import (
	"bufio"
	"bytes"
	"encoding/csv"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
)

func main() {
	in := flag.String("i", "", "输入 CSV 文件（默认 stdin）")
	out := flag.String("o", "", "输出 JSON 文件（默认 stdout）")
	compact := flag.Bool("compact", false, "紧凑输出（默认带缩进）")
	flag.Parse()

	var r io.Reader = os.Stdin
	if *in != "" {
		f, err := os.Open(*in)
		if err != nil {
			fmt.Fprintln(os.Stderr, "打开输入失败:", err)
			os.Exit(1)
		}
		defer f.Close()
		r = f
	}
	r = bufio.NewReader(r)

	var w io.Writer = os.Stdout
	if *out != "" {
		f, err := os.Create(*out)
		if err != nil {
			fmt.Fprintln(os.Stderr, "创建输出失败:", err)
			os.Exit(1)
		}
		defer f.Close()
		w = f
	}

	if err := runConvert(r, w, *compact); err != nil {
		fmt.Fprintln(os.Stderr, "转换失败:", err)
		os.Exit(1)
	}
}

// runConvert 将 CSV（首行为字段名）转为 JSON 数组写入 w。
func runConvert(r io.Reader, w io.Writer, compact bool) error {
	br := bufio.NewReader(r)
	// 剥离 UTF-8 BOM（EF BB BF），否则会污染首列字段名
	if first, err := br.Peek(3); err == nil && bytes.Equal(first, []byte{0xEF, 0xBB, 0xBF}) {
		br.Discard(3)
	}
	rows, err := csv.NewReader(br).ReadAll()
	if err != nil {
		return fmt.Errorf("解析 CSV: %w", err)
	}
	if len(rows) == 0 {
		return fmt.Errorf("CSV 为空")
	}

	header := rows[0]
	records := make([]map[string]string, 0, len(rows)-1)
	for _, row := range rows[1:] {
		rec := make(map[string]string, len(header))
		for i, h := range header {
			val := ""
			if i < len(row) {
				val = row[i]
			}
			rec[h] = val
		}
		records = append(records, rec)
	}

	var data []byte
	if compact {
		data, err = json.Marshal(records)
	} else {
		data, err = json.MarshalIndent(records, "", "  ")
	}
	if err != nil {
		return fmt.Errorf("生成 JSON: %w", err)
	}
	if _, err := w.Write(data); err != nil {
		return err
	}
	_, err = w.Write([]byte("\n"))
	return err
}
