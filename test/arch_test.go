package arch_test

import (
	"bytes"
	"encoding/json"
	"io"
	"os/exec"
	"strings"
	"testing"
)

const modulePrefix = "github.com/muxi-Infra/MAgent/pkg/"

type goPackage struct {
	ImportPath string   `json:"ImportPath"`
	Imports    []string `json:"Imports"`
}

// dependencyRule 定义某一层包禁止依赖的前缀列表。
type dependencyRule struct {
	sourcePrefix    string
	forbiddenPrefix []string
}

// TestPackageDependencyBoundaries 守护架构文档定义的单向依赖与隔离边界。
func TestPackageDependencyBoundaries(t *testing.T) {
	pkgs := listPackages(t, modulePrefix+"...")
	if len(pkgs) == 0 {
		t.Fatal("未发现任何 pkg/* 包")
	}

	rules := []dependencyRule{
		{
			// pkg/schema 是共用基础包，不允许依赖任何其他兄弟包。
			sourcePrefix: modulePrefix + "schema",
			forbiddenPrefix: []string{
				modulePrefix + "ai",
				modulePrefix + "agent",
				modulePrefix + "session",
				modulePrefix + "runtime",
			},
		},
		{
			// pkg/ai 不允许反向依赖上层包。
			sourcePrefix: modulePrefix + "ai",
			forbiddenPrefix: []string{
				modulePrefix + "agent",
				modulePrefix + "session",
				modulePrefix + "runtime",
			},
		},
		{
			// pkg/agent 不允许反向依赖 session/runtime，也不允许直接依赖具体 provider 实现。
			sourcePrefix: modulePrefix + "agent",
			forbiddenPrefix: []string{
				modulePrefix + "session",
				modulePrefix + "runtime",
				modulePrefix + "ai/providers",
			},
		},
		{
			// pkg/session 不允许反向依赖可选组装层 runtime。
			sourcePrefix: modulePrefix + "session",
			forbiddenPrefix: []string{
				modulePrefix + "runtime",
			},
		},
	}

	for _, pkg := range pkgs {
		for _, rule := range rules {
			if !matchPrefix(pkg.ImportPath, rule.sourcePrefix) {
				continue
			}
			for _, imp := range pkg.Imports {
				for _, forbidden := range rule.forbiddenPrefix {
					if matchPrefix(imp, forbidden) {
						t.Errorf("依赖越界: %s 不允许导入 %s（命中禁止前缀 %s）", pkg.ImportPath, imp, forbidden)
					}
				}
			}
		}
	}
}

func listPackages(t *testing.T, pattern string) []goPackage {
	t.Helper()

	cmd := exec.Command("go", "list", "-json", pattern)
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("执行 go list 失败: %v", err)
	}

	var pkgs []goPackage
	dec := json.NewDecoder(bytes.NewReader(out))
	for {
		var p goPackage
		if err := dec.Decode(&p); err == io.EOF {
			break
		} else if err != nil {
			t.Fatalf("解析 go list 输出失败: %v", err)
		}
		pkgs = append(pkgs, p)
	}
	return pkgs
}

// matchPrefix 按完整包路径段匹配，避免把 pkg/ai 误匹配成 pkg/ai_extra。
func matchPrefix(path, prefix string) bool {
	return path == prefix || strings.HasPrefix(path, prefix+"/")
}
