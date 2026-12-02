package prompts

import (
	"fmt"
	"strings"

	"go.yaml.in/yaml/v4"

	rootprompts "github.com/commoddity/tributary/prompts"
)

// Loader reads embedded Dotprompt files.
type Loader struct{}

// Version returns metadata.version for a prompt file.
func (Loader) Version(name string) (string, error) {
	body, err := rootprompts.FS.ReadFile(name)
	if err != nil {
		return "", err
	}
	return parseVersion(body)
}

// Text returns prompt body without front matter.
func (Loader) Text(name string) (string, error) {
	body, err := rootprompts.FS.ReadFile(name)
	if err != nil {
		return "", err
	}
	return stripFrontMatter(body), nil
}

func parseVersion(body []byte) (string, error) {
	if !strings.HasPrefix(string(body), "---\n") {
		return "", fmt.Errorf("prompts: missing front matter in %s", "prompt")
	}
	end := strings.Index(string(body)[4:], "\n---")
	if end < 0 {
		return "", fmt.Errorf("prompts: invalid front matter")
	}
	block := string(body)[4 : 4+end]
	var meta struct {
		Metadata struct {
			Version string `yaml:"version"`
		} `yaml:"metadata"`
	}
	if err := yaml.Unmarshal([]byte(block), &meta); err != nil {
		return "", err
	}
	if meta.Metadata.Version == "" {
		return "", fmt.Errorf("prompts: missing metadata.version")
	}
	return meta.Metadata.Version, nil
}

func stripFrontMatter(body []byte) string {
	s := string(body)
	if !strings.HasPrefix(s, "---\n") {
		return strings.TrimSpace(s)
	}
	end := strings.Index(s[4:], "\n---")
	if end < 0 {
		return strings.TrimSpace(s)
	}
	return strings.TrimSpace(s[4+end+5:])
}
