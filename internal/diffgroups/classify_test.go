package diffgroups

import (
	"encoding/json"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

type diffConfig struct {
	Groups []struct {
		ID              string   `json:"id"`
		Label           string   `json:"label"`
		IncludeSuffixes []string `json:"includeSuffixes"`
		ExcludeSuffixes []string `json:"excludeSuffixes"`
	} `json:"groups"`
	FallbackLabel string `json:"fallbackLabel"`
}

func TestGoFilesUseGoSuffixGroups(t *testing.T) {
	root := repoRoot(t)
	config := loadConfig(t, filepath.Join(root, ".github", "pr-diff-groups.json"))
	var tests, runtime int
	err := filepath.WalkDir(root, func(path string, entry os.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if entry.IsDir() {
			if entry.Name() == ".git" {
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(path, ".go") {
			return nil
		}
		rel, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}
		rel = filepath.ToSlash(rel)
		group := firstGroup(config, rel)
		if strings.HasSuffix(rel, "_test.go") {
			tests++
			if group != "tests" {
				t.Errorf("%s is %s; set the tests group's includeSuffixes to [\"_test.go\"] ahead of the .go group in .github/pr-diff-groups.json", rel, groupName(config, group))
			}
			return nil
		}
		runtime++
		if group != "runtime" {
			t.Errorf("%s is %s; set the runtime group's includeSuffixes to [\".go\"] and excludeSuffixes to [\"_test.go\"] in .github/pr-diff-groups.json", rel, groupName(config, group))
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if tests == 0 || runtime == 0 {
		t.Fatalf("walk found %d Go tests and %d other Go files", tests, runtime)
	}
}

func TestTypeScriptSuffixesLeaveGoFilesInFallback(t *testing.T) {
	config := diffConfig{
		FallbackLabel: "その他",
		Groups: []struct {
			ID              string   `json:"id"`
			Label           string   `json:"label"`
			IncludeSuffixes []string `json:"includeSuffixes"`
			ExcludeSuffixes []string `json:"excludeSuffixes"`
		}{
			{ID: "tests", Label: "テスト", IncludeSuffixes: []string{".test.ts"}},
			{ID: "runtime", Label: "実行コード", IncludeSuffixes: []string{".ts"}, ExcludeSuffixes: []string{".test.ts"}},
		},
	}
	for _, name := range []string{"internal/report/collect.go", "internal/report/collect_test.go"} {
		if group := firstGroup(config, name); group != "" {
			t.Fatalf("%s matched group %s under the TypeScript suffixes from the initial pr-diff-groups.json; Go files must stay in the fallback until the suffixes are .go and _test.go", name, group)
		}
	}
}

func firstGroup(config diffConfig, filename string) string {
	for _, group := range config.Groups {
		if hasSuffix(filename, group.IncludeSuffixes) && !hasSuffix(filename, group.ExcludeSuffixes) {
			return group.ID
		}
	}
	return ""
}

func hasSuffix(filename string, suffixes []string) bool {
	for _, suffix := range suffixes {
		if strings.HasSuffix(filename, suffix) {
			return true
		}
	}
	return false
}

func groupName(config diffConfig, id string) string {
	if id == "" {
		if config.FallbackLabel != "" {
			return config.FallbackLabel
		}
		return "fallback"
	}
	for _, group := range config.Groups {
		if group.ID == id {
			return group.Label
		}
	}
	return id
}

func loadConfig(t *testing.T, path string) diffConfig {
	t.Helper()
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var config diffConfig
	if err := json.Unmarshal(raw, &config); err != nil {
		t.Fatal(err)
	}
	return config
}

func repoRoot(t *testing.T) string {
	t.Helper()
	_, file, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("test file path is unavailable")
	}
	return filepath.Clean(filepath.Join(filepath.Dir(file), "..", ".."))
}
