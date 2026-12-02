// Package config loads the process configuration from one YAML file and
// TRIBUTARY_* environment variables. It is the only package that reads the
// environment.
package config

import (
	"bytes"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"os"
	"slices"
	"strconv"
	"strings"
	"time"

	"go.yaml.in/yaml/v4"
)

// Config is the validated process configuration.
type Config struct {
	HTTPListen       string
	ShutdownTimeout  time.Duration
	LogLevel         slog.Level
	MaxDocumentBytes int
	MaxTokens        int
	TranscriptWindow time.Duration
	DatabaseURL      string
	DevToken         string
}

const (
	envPrefix   = "TRIBUTARY_"
	envConfig   = "TRIBUTARY_CONFIG"
	defaultPath = "tributary.yaml"
)

// allowed maps each non-secret YAML section to its keys.
var allowed = map[string][]string{
	"http":   {"listen", "shutdown_timeout"},
	"log":    {"level"},
	"ingest": {"max_document_bytes"},
	"chunk":  {"max_tokens", "transcript_window"},
}

// secretSections are YAML namespaces whose values come only from the environment.
var secretSections = map[string]bool{"db": true, "auth": true}

// envKeys maps non-secret environment variables to dotted YAML keys.
var envKeys = map[string]string{
	"TRIBUTARY_HTTP__LISTEN":               "http.listen",
	"TRIBUTARY_HTTP__SHUTDOWN_TIMEOUT":     "http.shutdown_timeout",
	"TRIBUTARY_LOG__LEVEL":                 "log.level",
	"TRIBUTARY_INGEST__MAX_DOCUMENT_BYTES": "ingest.max_document_bytes",
	"TRIBUTARY_CHUNK__MAX_TOKENS":          "chunk.max_tokens",
	"TRIBUTARY_CHUNK__TRANSCRIPT_WINDOW":   "chunk.transcript_window",
}

var defaults = map[string]string{
	"http.listen":               "127.0.0.1:8080",
	"http.shutdown_timeout":     "10s",
	"log.level":                 "info",
	"ingest.max_document_bytes": "10000000",
	"chunk.max_tokens":          "400",
	"chunk.transcript_window":   "90s",
}

const (
	maxDocumentBytesCeiling = 50000000
	minChunkTokens          = 300
	maxChunkTokens          = 500
	minTranscriptWindow     = 60 * time.Second
	maxTranscriptWindow     = 120 * time.Second
)

var levels = map[string]slog.Level{
	"debug": slog.LevelDebug,
	"info":  slog.LevelInfo,
	"warn":  slog.LevelWarn,
	"error": slog.LevelError,
}

// Load reads the YAML file at path and applies the process environment.
func Load(path string) (Config, error) {
	return load(path, os.Environ())
}

// PathFromFlag returns the config path: the flag, else TRIBUTARY_CONFIG, else tributary.yaml.
func PathFromFlag(flag string) string {
	return pathFromFlag(flag, os.Environ())
}

func pathFromFlag(flag string, environ []string) string {
	if flag != "" {
		return flag
	}
	for _, kv := range environ {
		if name, value, _ := strings.Cut(kv, "="); name == envConfig && value != "" {
			return value
		}
	}
	return defaultPath
}

func load(path string, environ []string) (Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return Config{}, fmt.Errorf("config: open %s: %w", path, unwrapPath(err))
	}
	values, err := parseYAML(data)
	if err != nil {
		return Config{}, err
	}
	var cfg Config
	for _, kv := range environ {
		name, value, _ := strings.Cut(kv, "=")
		if !strings.HasPrefix(name, envPrefix) {
			continue
		}
		switch name {
		case envConfig:
		case "TRIBUTARY_DB__URL":
			cfg.DatabaseURL = value
		case "TRIBUTARY_AUTH__DEV_TOKEN":
			cfg.DevToken = value
		default:
			key, ok := envKeys[name]
			if !ok {
				return Config{}, fmt.Errorf("config: unknown environment variable %q", name)
			}
			values[key] = value
		}
	}
	for key, value := range defaults {
		if _, ok := values[key]; !ok {
			values[key] = value
		}
	}

	_, port, err := net.SplitHostPort(values["http.listen"])
	if err != nil || port == "" {
		return Config{}, fmt.Errorf("config: invalid http.listen")
	}
	cfg.HTTPListen = values["http.listen"]
	timeout, err := time.ParseDuration(values["http.shutdown_timeout"])
	if err != nil || timeout <= 0 {
		return Config{}, fmt.Errorf("config: invalid http.shutdown_timeout")
	}
	cfg.ShutdownTimeout = timeout
	level, ok := levels[values["log.level"]]
	if !ok {
		return Config{}, fmt.Errorf("config: invalid log.level")
	}
	cfg.LogLevel = level
	maxBytes, err := strconv.ParseInt(values["ingest.max_document_bytes"], 10, 64)
	if err != nil || maxBytes < 1 || maxBytes > maxDocumentBytesCeiling {
		return Config{}, fmt.Errorf("config: invalid ingest.max_document_bytes")
	}
	cfg.MaxDocumentBytes = int(maxBytes)
	maxTokens, err := strconv.ParseInt(values["chunk.max_tokens"], 10, 64)
	if err != nil || maxTokens < minChunkTokens || maxTokens > maxChunkTokens {
		return Config{}, fmt.Errorf("config: invalid chunk.max_tokens")
	}
	cfg.MaxTokens = int(maxTokens)
	window, err := time.ParseDuration(values["chunk.transcript_window"])
	if err != nil || window < minTranscriptWindow || window > maxTranscriptWindow {
		return Config{}, fmt.Errorf("config: invalid chunk.transcript_window")
	}
	cfg.TranscriptWindow = window
	return cfg, nil
}

// unwrapPath drops the *PathError wrapper so the message names the path once.
func unwrapPath(err error) error {
	if pe := (*os.PathError)(nil); errors.As(err, &pe) {
		return pe.Err
	}
	return err
}

// parseYAML returns the dotted keys present in data. Errors name the key and
// never include its value.
func parseYAML(data []byte) (map[string]string, error) {
	values := map[string]string{}
	data = bytes.TrimSpace(data)
	if len(data) == 0 {
		return values, nil
	}
	var docs []yaml.Node
	if err := yaml.Load(data, &docs, yaml.WithAllDocuments(), yaml.WithKnownFields(), yaml.WithUniqueKeys()); err != nil {
		return nil, fmt.Errorf("config: parse: %w", err)
	}
	if len(docs) == 0 {
		return values, nil
	}
	if len(docs) > 1 {
		return nil, fmt.Errorf("config: expected one YAML document")
	}
	root := &docs[0]
	if root.Kind == yaml.DocumentNode && len(root.Content) == 1 {
		root = root.Content[0]
	}
	if isNull(root) {
		return values, nil
	}
	if root.Kind != yaml.MappingNode {
		return nil, fmt.Errorf("config: top level must be a mapping")
	}
	seen := map[string]bool{}
	for i := 0; i+1 < len(root.Content); i += 2 {
		section, body := root.Content[i].Value, root.Content[i+1]
		if seen[section] {
			return nil, fmt.Errorf("config: duplicate key %q", section)
		}
		seen[section] = true
		if secretSections[section] {
			return nil, fmt.Errorf("config: secret key %q is not allowed in YAML", section)
		}
		keys, ok := allowed[section]
		if !ok {
			return nil, fmt.Errorf("config: unknown key %q", section)
		}
		if isNull(body) {
			continue
		}
		if body.Kind != yaml.MappingNode {
			return nil, fmt.Errorf("config: invalid %s", section)
		}
		for j := 0; j+1 < len(body.Content); j += 2 {
			name, value := body.Content[j].Value, body.Content[j+1]
			key := section + "." + name
			if !slices.Contains(keys, name) {
				return nil, fmt.Errorf("config: unknown key %q", key)
			}
			if _, dup := values[key]; dup {
				return nil, fmt.Errorf("config: duplicate key %q", key)
			}
			if value.Kind != yaml.ScalarNode || isNull(value) {
				return nil, fmt.Errorf("config: invalid %s", key)
			}
			values[key] = value.Value
		}
	}
	return values, nil
}

func isNull(n *yaml.Node) bool {
	return n.Kind == yaml.ScalarNode && n.ShortTag() == "!!null"
}
