package main

import (
	"archive/zip"
	"fmt"
	"io"
	"os"
	"regexp"
	"strings"
)

func main() {
	path := `C:\Users\73655\Downloads\微小卫星批量自动化测试系统-数据库设计方案V1.11.docx`
	if len(os.Args) > 1 {
		path = os.Args[1]
	}
	r, err := zip.OpenReader(path)
	if err != nil {
		fmt.Println("open:", err)
		os.Exit(1)
	}
	defer r.Close()
	outPath := `h:\proCode\sat-telemetry-eval\backend\cmd\extract-docx\doc_extract.txt`
	var b strings.Builder
	tagRe := regexp.MustCompile(`<[^>]+>`)
	for _, f := range r.File {
		if f.Name != "word/document.xml" {
			continue
		}
		rc, err := f.Open()
		if err != nil {
			continue
		}
		raw, _ := io.ReadAll(rc)
		rc.Close()
		text := tagRe.ReplaceAllString(string(raw), "")
		text = strings.ReplaceAll(text, "&lt;", "<")
		text = strings.ReplaceAll(text, "&gt;", ">")
		text = strings.ReplaceAll(text, "&amp;", "&")
		b.WriteString(text)
	}
	_ = os.WriteFile(outPath, []byte(b.String()), 0644)
	// print lines containing keywords
	keywords := []string{"s_paradata", "satellite", "ht2_data", "超级表", "子表", "TDengine", "过程库", "393217", "serial", "卫星", "s_datablock", "s_tmpkgblock", "s_testrecord", "s_commandlog", "satellite_id", "tbname"}
	lines := strings.Split(b.String(), "\n")
	for _, line := range lines {
		l := strings.TrimSpace(line)
		if l == "" {
			continue
		}
		for _, kw := range keywords {
			if strings.Contains(l, kw) {
				fmt.Println(l)
				break
			}
		}
	}
	fmt.Println("\n--- full text saved to", outPath)
}
