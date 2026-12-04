package main

import (
	"errors"
	"net/url"
	"path"
	"path/filepath"
	"strings"
	"unicode"
)

func GetOutputName(uri *url.URL, output string) (string, error) {
	output = strings.TrimSpace(output)

	var (
		dir  string
		name string
	)

	if output != "" {
		dir, name = filepath.Split(output)
	}

	if name == "" {
		if uri == nil {
			return "", errors.New("cannot determine output name: nil URL")
		}

		name = path.Base(uri.Path)
	}

	name = sanitizeName(name)

	ext := path.Ext(name)
	if ext != "" {
		name = strings.TrimRight(strings.TrimSuffix(name, ext), ".")
	}

	if name == "" {
		return "", errors.New("invalid output name")
	}

	name += ".gif"

	if dir != "" {
		return filepath.Join(dir, name), nil
	}

	return name, nil
}

func sanitizeName(name string) string {
	name = strings.TrimSpace(name)
	if name == "" {
		return ""
	}

	var buf strings.Builder

	buf.Grow(len(name))

	var (
		last       byte
		pendingSep bool
	)

	for _, ch := range name {
		switch {
		case unicode.IsLetter(ch), unicode.IsDigit(ch):
			if pendingSep && buf.Len() > 0 && last != '_' && last != '-' && last != '.' {
				buf.WriteByte('_')
			}

			pendingSep = false

			buf.WriteRune(ch)
			last = 0
		case ch == '.', ch == '-', ch == '_':
			pendingSep = false

			buf.WriteByte(byte(ch))
			last = byte(ch)
		default:
			pendingSep = true
		}
	}

	return strings.TrimRight(buf.String(), ".")
}
