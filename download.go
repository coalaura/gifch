package main

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"net/url"
	"strconv"
	"strings"
	"syscall"
	"time"

	http "github.com/bogdanfinn/fhttp"
)

const maxResolveSteps = 5

type httpDoer interface {
	Do(*http.Request) (*http.Response, error)
}

type downloader struct {
	client  httpDoer
	retries int
	maxSize int64
}

func (fetcher *downloader) download(ctx context.Context, source *url.URL, output string) (string, error) {
	uri := *source

	TransformGifUrl(&uri)

	visited := make(map[string]struct{}, maxResolveSteps)

	referer := providerReferer(source)

	for range maxResolveSteps {
		address := uri.String()
		if _, exists := visited[address]; exists {
			return "", errors.New("image resolution loop detected")
		}

		visited[address] = struct{}{}

		response, err := fetcher.fetch(ctx, &uri, referer)
		if err != nil {
			return "", err
		}

		name, next, err := fetcher.consume(ctx, response, source, output)
		response.Body.Close()

		if err != nil {
			return "", err
		}

		if next == nil {
			return name, nil
		}

		referer = response.Request.URL
		uri = *next
	}

	return "", errors.New("too many image resolution steps")
}

func (fetcher *downloader) consume(ctx context.Context, response *http.Response, source *url.URL, output string) (string, *url.URL, error) {
	reader := bufio.NewReader(response.Body)

	prefix, err := reader.Peek(512)
	if err != nil && !errors.Is(err, io.EOF) {
		return "", nil, fmt.Errorf("read response: %w", err)
	}

	extension := imageExtension(prefix)
	if extension != "" {
		name, nameErr := outputName(source, output, extension)
		if nameErr != nil {
			return "", nil, nameErr
		}

		err = saveImage(ctx, name, reader, response.ContentLength, fetcher.maxSize)

		return name, nil, err
	}

	contentType := response.Header.Get("Content-Type")
	if !strings.HasPrefix(strings.ToLower(contentType), "text/html") && http.DetectContentType(prefix) != "text/html; charset=utf-8" {
		return "", nil, fmt.Errorf("response is not a GIF, WebP image, or HTML image page (content type %q)", contentType)
	}

	next, err := resolveImagePage(reader, response.Request.URL)

	return "", next, err
}

func (fetcher *downloader) fetch(ctx context.Context, uri, referer *url.URL) (*http.Response, error) {
	for attempt := 0; ; attempt++ {
		request, err := http.NewRequestWithContext(ctx, http.MethodGet, uri.String(), nil)
		if err != nil {
			return nil, err
		}

		request.Header.Set("Referer", browserReferer(uri, referer))
		request.Header = GetImageBrowserHeaders(request)

		response, err := fetcher.client.Do(request)
		delay := 250 * time.Millisecond << attempt

		if err == nil {
			if response.StatusCode == http.StatusOK {
				return response, nil
			}

			response.Body.Close()

			err = fmt.Errorf("GET %s: HTTP %d %s", uri.Redacted(), response.StatusCode, http.StatusText(response.StatusCode))

			if !retryStatus(response.StatusCode) || attempt >= fetcher.retries {
				return nil, err
			}

			delay = retryDelay(response.Header.Get("Retry-After"), delay, time.Now())
		} else {
			if response != nil && response.Body != nil {
				response.Body.Close()
			}

			if attempt >= fetcher.retries || !retryError(err) {
				return nil, err
			}
		}

		timer := time.NewTimer(delay)

		select {
		case <-ctx.Done():
			timer.Stop()

			return nil, ctx.Err()
		case <-timer.C:
		}
	}
}

func imageExtension(prefix []byte) string {
	if len(prefix) >= 13 && (string(prefix[:6]) == "GIF87a" || string(prefix[:6]) == "GIF89a") {
		return ".gif"
	}

	if len(prefix) >= 20 && string(prefix[:4]) == "RIFF" && string(prefix[8:12]) == "WEBP" {
		switch string(prefix[12:16]) {
		case "VP8 ", "VP8L", "VP8X":
			return ".webp"
		}
	}

	return ""
}

func retryStatus(status int) bool {
	return status == http.StatusRequestTimeout || status == http.StatusTooManyRequests || status == http.StatusInternalServerError || status == http.StatusBadGateway || status == http.StatusServiceUnavailable || status == http.StatusGatewayTimeout
}

func retryError(err error) bool {
	var networkError net.Error

	if errors.As(err, &networkError) && networkError.Timeout() {
		return true
	}

	return errors.Is(err, io.EOF) || errors.Is(err, io.ErrUnexpectedEOF) || errors.Is(err, syscall.ECONNRESET) || errors.Is(err, syscall.ECONNREFUSED)
}

func retryDelay(value string, fallback time.Duration, now time.Time) time.Duration {
	seconds, err := strconv.ParseUint(strings.TrimSpace(value), 10, 32)
	if err == nil {
		return max(fallback, time.Duration(seconds)*time.Second)
	}

	deadline, err := http.ParseTime(value)
	if err == nil {
		return max(fallback, deadline.Sub(now))
	}

	return fallback
}
