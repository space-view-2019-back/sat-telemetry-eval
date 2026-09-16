package main

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

type restResponse struct {
	Code       int             `json:"code"`
	Desc       string          `json:"desc"`
	ColumnMeta [][]interface{} `json:"column_meta"`
	Data       [][]interface{} `json:"data"`
	Rows       int             `json:"rows"`
}

type colDef struct {
	Name    string
	Type    string
	Len     int
	SQLType string
	IsTag   bool
}

type schema struct {
	dataCols []colDef
	tagCols  []colDef
}

type importer struct {
	host       string
	port       int
	user       string
	password   string
	database   string
	httpClient *http.Client
	auth       string
	batchBytes int
	workers    int
}

func main() {
	importDir := flag.String("importDir", `G:\telemetry-data\ht2_data_1month\export_ht2_202510_202602`, "导出根目录（自动识别嵌套 export_*）")
	host := flag.String("host", "127.0.0.1", "TDengine REST host")
	port := flag.Int("port", 6041, "TDengine REST port")
	user := flag.String("user", "root", "用户名")
	password := flag.String("password", "qq1234..", "密码")
	database := flag.String("database", "ht2_data", "目标库名")
	recreate := flag.Bool("recreate", true, "导入前 DROP+CREATE 数据库")
	batchBytes := flag.Int("batchBytes", 700*1024, "单次 INSERT SQL 字节上限")
	workers := flag.Int("workers", 4, "同表并发导入文件数")
	flag.Parse()

	root, err := resolveImportDir(*importDir)
	if err != nil {
		fatal(err)
	}

	imp := &importer{
		host:     *host,
		port:     *port,
		user:     *user,
		password: *password,
		database: *database,
		httpClient: &http.Client{
			Timeout: 10 * time.Minute,
			Transport: &http.Transport{
				Proxy:               nil,
				MaxIdleConns:        32,
				MaxIdleConnsPerHost: 16,
				IdleConnTimeout:     90 * time.Second,
			},
		},
		auth:       "Basic " + base64.StdEncoding.EncodeToString([]byte(*user+":"+*password)),
		batchBytes: *batchBytes,
		workers:    *workers,
	}

	fmt.Printf("==== Import ht2_data to local TDengine ====\n")
	fmt.Printf("Source : %s\n", root)
	fmt.Printf("Target : %s:%d/%s\n", imp.host, imp.port, imp.database)
	fmt.Printf("Workers: %d  batchBytes=%d\n\n", imp.workers, imp.batchBytes)

	if _, err := imp.exec("", "SELECT server_version()"); err != nil {
		fatal(fmt.Errorf("无法连接 TDengine REST: %w", err))
	}

	if *recreate {
		fmt.Printf("[%s] DROP DATABASE %s\n", now(), imp.database)
		if _, err := imp.exec("", "DROP DATABASE IF EXISTS "+quoteIdent(imp.database)); err != nil {
			fatal(err)
		}
	}
	createSQL := fmt.Sprintf("CREATE DATABASE IF NOT EXISTS %s KEEP 3650 DURATION 10", quoteIdent(imp.database))
	if _, err := imp.exec("", createSQL); err != nil {
		fatal(err)
	}
	fmt.Printf("[%s] database ready: %s\n", now(), imp.database)

	metaDir := filepath.Join(root, "meta")
	dataRoot := filepath.Join(root, "data")
	stables, err := loadStableNames(metaDir, dataRoot)
	if err != nil {
		fatal(err)
	}

	var grand int64
	started := time.Now()
	for _, stable := range stables {
		descPath := filepath.Join(metaDir, "describe_"+stable+".json")
		sch, err := loadSchema(descPath)
		if err != nil {
			fatal(fmt.Errorf("%s schema: %w", stable, err))
		}
		createStable := buildCreateStableSQL(stable, sch)
		fmt.Printf("\n==== %s ====\n[%s] %s\n", stable, now(), createStable)
		if _, err := imp.exec(imp.database, createStable); err != nil {
			fatal(err)
		}
		n, err := imp.importStable(stable, sch, filepath.Join(dataRoot, stable))
		if err != nil {
			fatal(err)
		}
		grand += n
		fmt.Printf("[%s] %s rows=%d\n", now(), stable, n)
	}

	fmt.Printf("\n==== verify COUNT(*) ====\n")
	for _, stable := range stables {
		resp, err := imp.exec(imp.database, "SELECT COUNT(*) FROM "+quoteIdent(stable))
		if err != nil {
			fmt.Printf("%s COUNT ERR: %v\n", stable, err)
			continue
		}
		cnt := ""
		if len(resp.Data) > 0 && len(resp.Data[0]) > 0 {
			cnt = fmt.Sprint(resp.Data[0][0])
		}
		fmt.Printf("%s count=%s\n", stable, cnt)
	}

	fmt.Printf("\nALL DONE. Imported rows: %d  elapsed=%s\n", grand, time.Since(started).Truncate(time.Second))
}

func resolveImportDir(dir string) (string, error) {
	candidates := []string{dir, filepath.Join(dir, filepath.Base(dir))}
	for _, c := range candidates {
		if fileExists(filepath.Join(c, "meta")) && fileExists(filepath.Join(c, "data")) {
			return c, nil
		}
	}
	return "", fmt.Errorf("未找到 meta/data 目录，检查: %s", dir)
}

func loadStableNames(metaDir, dataRoot string) ([]string, error) {
	stablesFile := filepath.Join(metaDir, "stables.json")
	if fileExists(stablesFile) {
		raw, err := os.ReadFile(stablesFile)
		if err != nil {
			return nil, err
		}
		raw = bytes.TrimPrefix(raw, []byte{0xEF, 0xBB, 0xBF})
		var obj restResponse
		if err := json.Unmarshal(raw, &obj); err != nil {
			return nil, err
		}
		names := make([]string, 0, len(obj.Data))
		for _, row := range obj.Data {
			if len(row) > 0 {
				names = append(names, fmt.Sprint(row[0]))
			}
		}
		if len(names) > 0 {
			return names, nil
		}
	}
	ents, err := os.ReadDir(dataRoot)
	if err != nil {
		return nil, err
	}
	var names []string
	for _, e := range ents {
		if e.IsDir() {
			names = append(names, e.Name())
		}
	}
	sort.Strings(names)
	return names, nil
}

func loadSchema(path string) (*schema, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	raw = bytes.TrimPrefix(raw, []byte{0xEF, 0xBB, 0xBF})
	var obj restResponse
	if err := json.Unmarshal(raw, &obj); err != nil {
		return nil, err
	}
	sch := &schema{}
	for _, row := range obj.Data {
		if len(row) < 4 {
			continue
		}
		name := fmt.Sprint(row[0])
		typ := strings.ToUpper(fmt.Sprint(row[1]))
		length := toInt(row[2])
		note := strings.ToUpper(fmt.Sprint(row[3]))
		c := colDef{Name: name, Type: typ, Len: length, SQLType: mapTdType(typ, length), IsTag: note == "TAG"}
		if c.IsTag {
			sch.tagCols = append(sch.tagCols, c)
		} else {
			sch.dataCols = append(sch.dataCols, c)
		}
	}
	if len(sch.dataCols) == 0 {
		return nil, fmt.Errorf("no data columns in %s", path)
	}
	return sch, nil
}

func mapTdType(typ string, length int) string {
	switch typ {
	case "TIMESTAMP":
		return "TIMESTAMP"
	case "BIGINT":
		return "BIGINT"
	case "INT":
		return "INT"
	case "DOUBLE":
		return "DOUBLE"
	case "FLOAT":
		return "FLOAT"
	case "BOOL", "BOOLEAN":
		return "BOOL"
	case "NCHAR":
		if length > 0 {
			return fmt.Sprintf("NCHAR(%d)", length)
		}
		return "NCHAR(255)"
	case "VARCHAR", "BINARY":
		if length > 0 {
			return fmt.Sprintf("%s(%d)", typ, length)
		}
		return typ + "(255)"
	default:
		return typ
	}
}

func buildCreateStableSQL(stable string, sch *schema) string {
	dataDefs := make([]string, 0, len(sch.dataCols))
	for _, c := range sch.dataCols {
		dataDefs = append(dataDefs, quoteIdent(c.Name)+" "+c.SQLType)
	}
	tagDefs := make([]string, 0, len(sch.tagCols))
	for _, c := range sch.tagCols {
		tagDefs = append(tagDefs, quoteIdent(c.Name)+" "+c.SQLType)
	}
	sql := "CREATE STABLE IF NOT EXISTS " + quoteIdent(stable) + " (" + strings.Join(dataDefs, ", ") + ")"
	if len(tagDefs) > 0 {
		sql += " TAGS (" + strings.Join(tagDefs, ", ") + ")"
	}
	return sql
}

func (imp *importer) importStable(stable string, sch *schema, dataDir string) (int64, error) {
	matches, err := filepath.Glob(filepath.Join(dataDir, "part_*.json"))
	if err != nil {
		return 0, err
	}
	sort.Strings(matches)
	if len(matches) == 0 {
		fmt.Println("  [skip] no data files")
		return 0, nil
	}

	var total atomic.Int64
	var firstErr error
	var errOnce sync.Once
	sem := make(chan struct{}, imp.workers)
	var wg sync.WaitGroup
	var mu sync.Mutex
	doneFiles := 0

	for _, file := range matches {
		file := file
		wg.Add(1)
		sem <- struct{}{}
		go func() {
			defer wg.Done()
			defer func() { <-sem }()
			n, err := imp.importPart(stable, sch, file)
			if err != nil {
				errOnce.Do(func() { firstErr = fmt.Errorf("%s: %w", filepath.Base(file), err) })
				return
			}
			cur := total.Add(n)
			mu.Lock()
			doneFiles++
			idx := doneFiles
			mu.Unlock()
			fmt.Printf("  [%s] %s rows=%d file=%d/%d imported=%d\n", now(), filepath.Base(file), n, idx, len(matches), cur)
		}()
	}
	wg.Wait()
	return total.Load(), firstErr
}

type partFile struct {
	ColumnMeta [][]interface{} `json:"column_meta"`
	Data       [][]interface{} `json:"data"`
}

type pending struct {
	tb     string
	tags   string
	values string
}

func (imp *importer) importPart(stable string, sch *schema, path string) (int64, error) {
	f, err := os.Open(path)
	if err != nil {
		return 0, err
	}
	defer f.Close()

	var r io.Reader = f
	bom := make([]byte, 3)
	n, _ := f.Read(bom)
	if n == 3 && bom[0] == 0xEF && bom[1] == 0xBB && bom[2] == 0xBF {
		r = f
	} else {
		r = io.MultiReader(bytes.NewReader(bom[:n]), f)
	}

	dec := json.NewDecoder(r)
	dec.UseNumber()
	var part partFile
	if err := dec.Decode(&part); err != nil {
		return 0, fmt.Errorf("json: %w", err)
	}

	colNames := make([]string, 0, len(part.ColumnMeta))
	for _, c := range part.ColumnMeta {
		if len(c) == 0 {
			colNames = append(colNames, "")
			continue
		}
		colNames = append(colNames, fmt.Sprint(c[0]))
	}
	tbIdx := indexOf(colNames, "tbname")
	if tbIdx < 0 {
		return 0, fmt.Errorf("tbname column missing")
	}
	dataIdx := make([]int, len(sch.dataCols))
	for i, c := range sch.dataCols {
		idx := indexOf(colNames, c.Name)
		if idx < 0 {
			return 0, fmt.Errorf("data column %s missing", c.Name)
		}
		dataIdx[i] = idx
	}
	tagIdx := make([]int, len(sch.tagCols))
	for i, c := range sch.tagCols {
		idx := indexOf(colNames, c.Name)
		if idx < 0 {
			return 0, fmt.Errorf("tag column %s missing", c.Name)
		}
		tagIdx[i] = idx
	}

	batch := make([]pending, 0, 256)
	batchSize := 0
	var imported int64

	flush := func() error {
		if len(batch) == 0 {
			return nil
		}
		sql := buildInsertSQL(stable, batch)
		if _, err := imp.exec(imp.database, sql); err != nil {
			return err
		}
		imported += int64(len(batch))
		batch = batch[:0]
		batchSize = 0
		return nil
	}

	for _, row := range part.Data {
		if len(row) == 0 {
			continue
		}
		tb := strings.TrimSpace(fmt.Sprint(row[tbIdx]))
		if tb == "" || tb == "<nil>" {
			return imported, fmt.Errorf("empty tbname")
		}
		tagVals := make([]string, len(sch.tagCols))
		for i, c := range sch.tagCols {
			tagVals[i] = escapeSQLValue(cellAt(row, tagIdx[i]), c.Type)
		}
		dataVals := make([]string, len(sch.dataCols))
		for i, c := range sch.dataCols {
			dataVals[i] = escapeSQLValue(cellAt(row, dataIdx[i]), c.Type)
		}
		p := pending{
			tb:     tb,
			tags:   strings.Join(tagVals, ", "),
			values: "(" + strings.Join(dataVals, ", ") + ")",
		}
		need := len(p.tb) + len(p.tags) + len(p.values) + 64
		if batchSize+need > imp.batchBytes && len(batch) > 0 {
			if err := flush(); err != nil {
				return imported, err
			}
		}
		batch = append(batch, p)
		batchSize += need
	}
	if err := flush(); err != nil {
		return imported, err
	}
	return imported, nil
}

func buildInsertSQL(stable string, batch []pending) string {
	var b strings.Builder
	b.Grow(len(batch) * 128)
	b.WriteString("INSERT INTO")
	prevTB := ""
	for _, p := range batch {
		if p.tb != prevTB {
			b.WriteByte(' ')
			b.WriteString(quoteIdent(p.tb))
			b.WriteString(" USING ")
			b.WriteString(quoteIdent(stable))
			b.WriteString(" TAGS (")
			b.WriteString(p.tags)
			b.WriteString(") VALUES ")
			b.WriteString(p.values)
			prevTB = p.tb
			continue
		}
		b.WriteByte(' ')
		b.WriteString(p.values)
	}
	return b.String()
}

func cellAt(row []interface{}, idx int) interface{} {
	if idx < 0 || idx >= len(row) {
		return nil
	}
	return row[idx]
}

func escapeSQLValue(val interface{}, colType string) string {
	if val == nil {
		if isTextType(colType) {
			return "''"
		}
		return "NULL"
	}
	switch v := val.(type) {
	case json.Number:
		s := v.String()
		if s == "" {
			if isNumericType(colType) {
				return "NULL"
			}
			return "''"
		}
		if isTextType(colType) || colType == "TIMESTAMP" {
			return "'" + strings.ReplaceAll(formatTimestamp(s), "'", "''") + "'"
		}
		return s
	case string:
		if v == "" || strings.EqualFold(v, "null") {
			if isNumericType(colType) {
				return "NULL"
			}
			if colType == "TIMESTAMP" {
				return "NULL"
			}
			return "''"
		}
		if colType == "TIMESTAMP" {
			return "'" + strings.ReplaceAll(formatTimestamp(v), "'", "''") + "'"
		}
		if isNumericType(colType) {
			return v
		}
		return "'" + strings.ReplaceAll(v, "'", "''") + "'"
	case bool:
		if v {
			return "true"
		}
		return "false"
	case float64:
		if isTextType(colType) || colType == "TIMESTAMP" {
			return "'" + fmt.Sprint(v) + "'"
		}
		return fmt.Sprintf("%v", v)
	default:
		s := strings.TrimSpace(fmt.Sprint(v))
		if s == "" || s == "<nil>" {
			if isNumericType(colType) || colType == "TIMESTAMP" {
				return "NULL"
			}
			return "''"
		}
		if isNumericType(colType) {
			return s
		}
		if colType == "TIMESTAMP" {
			return "'" + strings.ReplaceAll(formatTimestamp(s), "'", "''") + "'"
		}
		return "'" + strings.ReplaceAll(s, "'", "''") + "'"
	}
}

func formatTimestamp(s string) string {
	s = strings.ReplaceAll(s, "T", " ")
	s = strings.TrimSuffix(s, "Z")
	if i := strings.LastIndexAny(s, "+-"); i > 10 {
		// 去掉 +08:00 / -08:00
		if strings.Contains(s[i:], ":") {
			s = s[:i]
		}
	}
	return strings.TrimSpace(s)
}

func isNumericType(t string) bool {
	switch t {
	case "INT", "BIGINT", "DOUBLE", "FLOAT", "BOOL", "BOOLEAN", "TINYINT", "SMALLINT", "UTINYINT", "USMALLINT", "UINT", "UBIGINT":
		return true
	default:
		return false
	}
}

func isTextType(t string) bool {
	switch t {
	case "NCHAR", "VARCHAR", "BINARY", "JSON":
		return true
	default:
		return false
	}
}

func (imp *importer) exec(db, sqlText string) (*restResponse, error) {
	url := fmt.Sprintf("http://%s:%d/rest/sql", imp.host, imp.port)
	if db != "" {
		url += "/" + db
	}
	url += "?tz=Asia/Shanghai"

	var lastErr error
	for attempt := 1; attempt <= 4; attempt++ {
		req, err := http.NewRequest(http.MethodPost, url, bytes.NewBufferString(sqlText))
		if err != nil {
			return nil, err
		}
		req.Header.Set("Authorization", imp.auth)
		req.Header.Set("Content-Type", "text/plain; charset=utf-8")
		resp, err := imp.httpClient.Do(req)
		if err != nil {
			lastErr = err
			time.Sleep(time.Duration(attempt) * time.Second)
			continue
		}
		body, err := io.ReadAll(io.LimitReader(resp.Body, 16<<20))
		resp.Body.Close()
		if err != nil {
			lastErr = err
			time.Sleep(time.Duration(attempt) * time.Second)
			continue
		}
		var out restResponse
		if err := json.Unmarshal(body, &out); err != nil {
			return nil, fmt.Errorf("解析响应失败: %w body=%s", err, truncate(string(body), 256))
		}
		if out.Code != 0 {
			desc := out.Desc
			if desc == "" {
				desc = fmt.Sprintf("code=%d", out.Code)
			}
			// 可重试的短暂错误
			if attempt < 4 && (strings.Contains(desc, "timeout") || strings.Contains(desc, "Rpc network") || strings.Contains(desc, "out of memory")) {
				time.Sleep(time.Duration(attempt) * 2 * time.Second)
				lastErr = fmt.Errorf("TDengine SQL 失败: %s", desc)
				continue
			}
			return nil, fmt.Errorf("TDengine SQL 失败: %s", desc)
		}
		return &out, nil
	}
	return nil, lastErr
}

func quoteIdent(name string) string {
	return "`" + strings.ReplaceAll(name, "`", "") + "`"
}

func indexOf(cols []string, name string) int {
	for i, c := range cols {
		if c == name {
			return i
		}
	}
	return -1
}

func toInt(v interface{}) int {
	switch x := v.(type) {
	case float64:
		return int(x)
	case json.Number:
		n, _ := x.Int64()
		return int(n)
	case int:
		return x
	default:
		var n int
		fmt.Sscanf(fmt.Sprint(v), "%d", &n)
		return n
	}
}

func fileExists(p string) bool {
	_, err := os.Stat(p)
	return err == nil
}

func now() string {
	return time.Now().Format("15:04:05")
}

func truncate(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n] + "..."
}

func fatal(err error) {
	fmt.Fprintf(os.Stderr, "ERROR: %v\n", err)
	os.Exit(1)
}
