package algorithm

import (
	"embed"
	"encoding/json"
	"fmt"
	"io/fs"
	"strings"
)

//go:embed builtin/*
var builtinFS embed.FS

// BuiltinJSManifest 内置 JS 算法清单
type BuiltinJSManifest struct {
	Algorithms []BuiltinJSAlgorithmDef `json:"algorithms"`
}

// BuiltinJSAlgorithmDef 内置 JS 算法定义
type BuiltinJSAlgorithmDef struct {
	Code         string           `json:"code"`
	Name         string           `json:"name"`
	Description  string           `json:"description"`
	Category     string           `json:"category"`
	File         string           `json:"file"`
	ParamSchema  interface{}      `json:"paramSchema"`
	KVParams     []KVParamMapping `json:"kvParams,omitempty"`
	OutputFormat *OutputFormat    `json:"outputFormat,omitempty"`
}

// LoadBuiltinJS 加载所有编译时嵌入的内置 JS 算法
func LoadBuiltinJS() ([]AlgorithmExecutor, error) {
	// 检查 builtin 目录是否存在
	entries, err := fs.ReadDir(builtinFS, "builtin")
	if err != nil {
		// 目录不存在时返回空列表（兼容无 JS 算法的场景）
		return nil, nil
	}

	manifestData, err := fs.ReadFile(builtinFS, "builtin/manifest.json")
	if err != nil {
		// 没有 manifest 文件，返回空
		_ = entries
		return nil, nil
	}

	var manifest BuiltinJSManifest
	if err := json.Unmarshal(manifestData, &manifest); err != nil {
		return nil, fmt.Errorf("解析内置 JS 算法清单失败: %w", err)
	}

	executors := make([]AlgorithmExecutor, 0, len(manifest.Algorithms))

	for _, alg := range manifest.Algorithms {
		executor, err := loadEmbeddedJS(alg)
		if err != nil {
			return nil, fmt.Errorf("加载 JS 算法 %s 失败: %w", alg.Code, err)
		}
		executors = append(executors, executor)
	}

	return executors, nil
}

func loadEmbeddedJS(alg BuiltinJSAlgorithmDef) (*JSExecutor, error) {
	// 安全检查：禁止文件路径穿越
	if strings.Contains(alg.File, "..") {
		return nil, fmt.Errorf("不安全的文件路径: %s", alg.File)
	}

	jsPath := "builtin/" + alg.File
	sourceCode, err := fs.ReadFile(builtinFS, jsPath)
	if err != nil {
		return nil, fmt.Errorf("读取 JS 文件 %s 失败: %w", alg.File, err)
	}

	base := NewBaseExecutorWithKV(
		AlgorithmCode(alg.Code),
		alg.Name,
		alg.Description,
		alg.Category,
		alg.ParamSchema,
		alg.KVParams,
		alg.OutputFormat,
	)

	executor, err := NewJSExecutor(base, string(sourceCode))
	if err != nil {
		return nil, err
	}

	return executor, nil
}
