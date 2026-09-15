package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
)

type part struct {
	ColumnMeta [][]interface{} `json:"column_meta"`
	Data       [][]interface{} `json:"data"`
}

func main() {
	root := `G:\telemetry-data\ht2_data_1month\data`
	stables := []string{"s_paradata", "s_datablock", "s_tmpkgblock", "s_testrecord", "s_commandlog"}
	for _, stable := range stables {
		dir := filepath.Join(root, stable)
		files, err := filepath.Glob(filepath.Join(dir, "part_*.json"))
		if err != nil || len(files) == 0 {
			fmt.Printf("\n==== %s: no files ====\n", stable)
			continue
		}
		sort.Strings(files)
		total := 0
		sats := map[string]int{}
		tbs := map[string]int{}
		for _, f := range files {
			b, err := os.ReadFile(f)
			if err != nil {
				fmt.Println("read err", f, err)
				continue
			}
			b = bytes.TrimPrefix(b, []byte{0xEF, 0xBB, 0xBF})
			var p part
			if err := json.Unmarshal(b, &p); err != nil {
				fmt.Println("json err", f, err)
				continue
			}
			cols := make([]string, 0, len(p.ColumnMeta))
			for _, c := range p.ColumnMeta {
				if len(c) > 0 {
					cols = append(cols, fmt.Sprint(c[0]))
				}
			}
			satIdx, tbIdx := -1, -1
			for i, c := range cols {
				switch c {
				case "satellite_id":
					satIdx = i
				case "tbname":
					tbIdx = i
				}
			}
			for _, row := range p.Data {
				total++
				if satIdx >= 0 && satIdx < len(row) && row[satIdx] != nil {
					k := fmt.Sprint(row[satIdx])
					sats[k]++
				}
				if tbIdx >= 0 && tbIdx < len(row) && row[tbIdx] != nil {
					k := fmt.Sprint(row[tbIdx])
					tbs[k]++
				}
			}
		}
		fmt.Printf("\n==== export %s ====\n", stable)
		fmt.Printf("files=%d rows=%d\n", len(files), total)
		if len(sats) > 0 {
			fmt.Println("satellite_id:")
			keys := sortedKeys(sats)
			for _, k := range keys {
				fmt.Printf("  %s => %d\n", k, sats[k])
			}
		}
		if len(tbs) > 0 {
			fmt.Printf("distinct tbname=%d\n", len(tbs))
			type kv struct {
				k string
				v int
			}
			list := make([]kv, 0, len(tbs))
			for k, v := range tbs {
				list = append(list, kv{k, v})
			}
			sort.Slice(list, func(i, j int) bool { return list[i].v > list[j].v })
			limit := 15
			if len(list) < limit {
				limit = len(list)
			}
			for i := 0; i < limit; i++ {
				fmt.Printf("  %s => %d\n", list[i].k, list[i].v)
			}
		}
	}
}

func sortedKeys(m map[string]int) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Slice(keys, func(i, j int) bool {
		if len(keys[i]) == len(keys[j]) {
			return keys[i] < keys[j]
		}
		return len(keys[i]) < len(keys[j])
	})
	return keys
}
