// Command lsp turns `tinygo info -json` output into a .vscode/settings.json
// that points gopls at the tinygo goroot and build tags for the target.
package main

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
)

func main() {
	var info struct {
		GOROOT    string   `json:"goroot"`
		GOOS      string   `json:"goos"`
		GOARCH    string   `json:"goarch"`
		BuildTags []string `json:"build_tags"`
	}
	if err := json.NewDecoder(os.Stdin).Decode(&info); err != nil {
		fmt.Fprintln(os.Stderr, "decode tinygo info:", err)
		os.Exit(1)
	}
	settings := map[string]any{
		"go.toolsEnvVars": map[string]string{
			"GOOS":    info.GOOS,
			"GOARCH":  info.GOARCH,
			"GOROOT":  info.GOROOT,
			"GOFLAGS": "-tags=" + strings.Join(info.BuildTags, ","),
		},
		"editor.formatOnSave":     true,
		"editor.defaultFormatter": "golang.go",
	}
	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	enc.Encode(settings)
}
