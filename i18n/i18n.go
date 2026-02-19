package i18n

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
)

// I18n holds translations for multiple languages.
type I18n struct {
	mu   sync.RWMutex
	msgs map[string]map[string]string
}

// New creates I18n and loads JSON files from dir (e.g. "i18n").
func New(dir string) (*I18n, error) {
	i := &I18n{msgs: make(map[string]map[string]string)}
	langs := []string{"ru", "en", "uk"}
	for _, lang := range langs {
		path := filepath.Join(dir, lang+".json")
		data, err := os.ReadFile(path)
		if err != nil {
			return nil, fmt.Errorf("read %s: %w", path, err)
		}
		var m map[string]string
		if err := json.Unmarshal(data, &m); err != nil {
			return nil, fmt.Errorf("parse %s: %w", path, err)
		}
		i.msgs[lang] = m
	}
	return i, nil
}

// T returns translated string for lang and key. Falls back to "en" if lang unknown.
func (i *I18n) T(lang, key string) string {
	i.mu.RLock()
	defer i.mu.RUnlock()
	if m, ok := i.msgs[lang]; ok {
		if s, ok := m[key]; ok {
			return s
		}
	}
	if m, ok := i.msgs["en"]; ok {
		if s, ok := m[key]; ok {
			return s
		}
	}
	return key
}

// Tf returns translated string with format args (uses fmt.Sprintf).
func (i *I18n) Tf(lang, key string, args ...interface{}) string {
	return fmt.Sprintf(i.T(lang, key), args...)
}

// GetLangFromCode maps Telegram language_code to supported lang (ru, en, uk).
func GetLangFromCode(code string) string {
	if code == "" {
		return "en"
	}
	c := strings.ToLower(strings.Split(code, "-")[0])
	switch {
	case strings.HasPrefix(c, "ru"):
		return "ru"
	case strings.HasPrefix(c, "uk"):
		return "uk"
	default:
		return "en"
	}
}
