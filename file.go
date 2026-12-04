package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"strings"
	"unicode"
)

func GetOutputName(uri *url.URL, output string) (string, error) {
	return outputName(uri, output, ".gif")
}

func outputName(uri *url.URL, output, extension string) (string, error) {
	output = strings.TrimSpace(output)

	var (
		dir  string
		name string
	)

	if output != "" {
		dir, name = filepath.Split(output)

		info, err := os.Stat(output)
		if err == nil && info.IsDir() {
			dir = output
			name = ""
		}
	}

	if name == "" {
		if uri == nil {
			return "", errors.New("cannot determine output name: nil URL")
		}

		name = path.Base(uri.Path)
		if name == "." || name == "/" {
			name = "image"
		}
	}

	name = sanitizeName(name)

	ext := path.Ext(name)
	if ext != "" {
		name = strings.TrimRight(strings.TrimSuffix(name, ext), ".")
	}

	if name == "" {
		return "", errors.New("invalid output name")
	}

	name += extension

	if dir != "" {
		return filepath.Join(dir, name), nil
	}

	return name, nil
}

func saveImage(ctx context.Context, name string, reader io.Reader, length, maxSize int64) error {
	if length > maxSize {
		return fmt.Errorf("image exceeds the %d-byte size limit", maxSize)
	}

	file, err := os.CreateTemp(filepath.Dir(name), ".gifch-*")
	if err != nil {
		return err
	}

	temporary := file.Name()

	defer func() {
		file.Close()
		os.Remove(temporary)
	}()

	// Copy directly to disk with bounded memory; the extra byte detects unknown-length overflows.
	written, err := io.Copy(file, io.LimitReader(reader, maxSize+1))
	if err != nil {
		return fmt.Errorf("download interrupted: %w", err)
	}

	if written > maxSize {
		return fmt.Errorf("image exceeds the %d-byte size limit", maxSize)
	}

	if length >= 0 && written != length {
		return fmt.Errorf("incomplete image: received %d of %d bytes", written, length)
	}

	err = ctx.Err()
	if err != nil {
		return err
	}

	err = file.Close()
	if err != nil {
		return err
	}

	// A same-directory rename preserves an existing destination until the download succeeds.
	return os.Rename(temporary, name)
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
