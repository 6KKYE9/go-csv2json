package main

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"
)

func convert(t *testing.T, in []byte, compact bool) string {
	t.Helper()
	var out bytes.Buffer
	if err := runConvert(bytes.NewReader(in), &out, compact); err != nil {
		t.Fatalf("runConvert 报错: %v", err)
	}
	return out.String()
}

func TestBasic(t *testing.T) {
	in := []byte("name,age\nAlice,30\nBob,25")
	got := convert(t, in, false)
	var arr []map[string]string
	if err := json.Unmarshal([]byte(got), &arr); err != nil {
		t.Fatalf("输出不是合法 JSON: %v\n%s", err, got)
	}
	if len(arr) != 2 || arr[0]["name"] != "Alice" || arr[1]["age"] != "25" {
		t.Fatalf("解析结果不符: %#v", arr)
	}
}

func TestStripBOM(t *testing.T) {
	in := append([]byte{0xEF, 0xBB, 0xBF}, []byte("name,age\nAlice,30")...)
	got := convert(t, in, false)
	if strings.Contains(got, "\uFEFF") {
		t.Fatalf("输出仍含 BOM 字符: %s", got)
	}
	var arr []map[string]string
	json.Unmarshal([]byte(got), &arr)
	if arr[0]["name"] != "Alice" {
		t.Fatalf("BOM 导致字段名污染: %#v", arr)
	}
}

func TestCompact(t *testing.T) {
	in := []byte("a,b\n1,2")
	got := convert(t, in, true)
	if strings.Contains(got, "\n  ") {
		t.Fatalf("compact 不应有缩进: %s", got)
	}
}
