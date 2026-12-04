package main

import (
	"errors"
	"io"
	"net/url"
	"path"
	"strings"

	"golang.org/x/net/html"
)

const maxPageSize = 2 << 20

func TransformGifUrl(uri *url.URL) {
	if uri == nil {
		return
	}

	host := strings.ToLower(uri.Hostname())
	pathname := strings.TrimRight(uri.Path, "/")

	switch host {
	case "tenor.com", "www.tenor.com":
		if strings.HasPrefix(pathname, "/view/") && !strings.HasSuffix(strings.ToLower(pathname), ".gif") {
			uri.Path = pathname + ".gif"
			uri.RawPath = ""
		}
	case "giphy.com", "www.giphy.com":
		section, slug, found := strings.Cut(strings.TrimPrefix(pathname, "/"), "/")
		if !found || (section != "gifs" && section != "stickers" && section != "embed") {
			return
		}

		identifier := slug[strings.LastIndexByte(slug, '-')+1:]
		if mediaID(identifier) {
			setMediaURL(uri, "media.giphy.com", "/media/"+identifier+"/giphy.gif")
		}
	case "imgur.com", "www.imgur.com", "m.imgur.com", "i.imgur.com":
		identifier := strings.TrimPrefix(pathname, "/")

		extension := strings.ToLower(path.Ext(identifier))
		if extension != "" && extension != ".gifv" && extension != ".mp4" {
			return
		}

		identifier = strings.TrimSuffix(identifier, path.Ext(identifier))
		if mediaID(identifier) {
			setMediaURL(uri, "i.imgur.com", "/"+identifier+".gif")
		}
	}
}

func resolveImagePage(reader io.Reader, page *url.URL) (*url.URL, error) {
	limited := &io.LimitedReader{R: reader, N: maxPageSize + 1}

	tokenizer := html.NewTokenizer(limited)
	tokenizer.SetMaxBuf(256 << 10)

	base := page

	var (
		baseSeen  bool
		best      string
		bestScore int
	)

	for {
		kind := tokenizer.Next()

		if limited.N == 0 {
			return nil, errors.New("image page exceeds the 2 MiB size limit")
		}

		if kind == html.ErrorToken {
			err := tokenizer.Err()
			if !errors.Is(err, io.EOF) {
				return nil, err
			}

			break
		}

		if kind == html.EndTagToken && bestScore >= 2 {
			tag, _ := tokenizer.TagName()
			if string(tag) == "head" {
				break
			}
		}

		if kind != html.StartTagToken && kind != html.SelfClosingTagToken {
			continue
		}

		tag, hasAttributes := tokenizer.TagName()
		tagName := string(tag)

		if !hasAttributes || (tagName != "meta" && tagName != "link" && tagName != "img" && tagName != "base") {
			continue
		}

		var (
			property string
			content  string
			href     string
			relation string
			source   string
		)

		for hasAttributes {
			key, value, more := tokenizer.TagAttr()
			hasAttributes = more

			switch string(key) {
			case "property", "name":
				property = strings.ToLower(string(value))
			case "content":
				content = string(value)
			case "href":
				href = string(value)
			case "rel":
				relation = strings.ToLower(string(value))
			case "src":
				source = string(value)
			}
		}

		candidate := ""

		switch tagName {
		case "base":
			if !baseSeen && href != "" {
				resolved, err := resolveMediaURL(page, href)
				if err == nil {
					base = resolved
					baseSeen = true
				}
			}
		case "meta":
			switch property {
			case "og:image", "og:image:url", "og:image:secure_url", "twitter:image", "twitter:image:src":
				candidate = content
			}
		case "link":
			for token := range strings.FieldsSeq(relation) {
				if token == "image_src" {
					candidate = href

					break
				}
			}
		case "img":
			candidate = source
		}

		if candidate == "" {
			continue
		}

		resolved, err := resolveMediaURL(base, candidate)
		if err != nil {
			continue
		}

		TransformGifUrl(resolved)

		score := mediaScore(resolved)
		if tagName == "img" && score == 1 {
			continue
		}

		if score > bestScore {
			best = candidate
			bestScore = score
		}
	}

	if best == "" {
		return nil, errors.New("no GIF or WebP image found on this page; try a direct image URL")
	}

	resolved, err := resolveMediaURL(base, best)
	if err != nil {
		return nil, err
	}

	TransformGifUrl(resolved)

	return resolved, nil
}

func validateURL(uri *url.URL) error {
	if uri == nil || (uri.Scheme != "http" && uri.Scheme != "https") || uri.Hostname() == "" || uri.User != nil {
		return errors.New("URL must be an absolute HTTP or HTTPS URL without credentials")
	}

	return nil
}

func providerReferer(uri *url.URL) *url.URL {
	host := strings.ToLower(uri.Hostname())
	providers := [...]string{"tenor.com", "giphy.com", "imgur.com", "klipy.com"}

	for _, provider := range providers {
		if host == provider || strings.HasSuffix(host, "."+provider) {
			return &url.URL{Scheme: "https", Host: provider, Path: "/"}
		}
	}

	return nil
}

func resolveMediaURL(base *url.URL, raw string) (*url.URL, error) {
	reference, err := url.Parse(strings.TrimSpace(raw))
	if err != nil {
		return nil, err
	}

	resolved := base.ResolveReference(reference)
	resolved.Fragment = ""
	resolved.RawFragment = ""

	err = validateURL(resolved)

	return resolved, err
}

func mediaScore(uri *url.URL) int {
	switch strings.ToLower(path.Ext(uri.Path)) {
	case ".gif":
		return 3
	case ".webp":
		return 2
	case "":
		return 1
	default:
		return 0
	}
}

func mediaID(identifier string) bool {
	if identifier == "" {
		return false
	}

	for _, char := range identifier {
		if (char < 'a' || char > 'z') && (char < 'A' || char > 'Z') && (char < '0' || char > '9') {
			return false
		}
	}

	return true
}

func setMediaURL(uri *url.URL, host, pathname string) {
	uri.Scheme = "https"
	uri.Host = host
	uri.Path = pathname
	uri.RawPath = ""
	uri.RawQuery = ""
	uri.ForceQuery = false
	uri.Fragment = ""
	uri.RawFragment = ""
}
