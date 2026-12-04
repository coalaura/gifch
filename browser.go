package main

import (
	"errors"
	"net/netip"
	"net/url"
	"strings"

	http "github.com/bogdanfinn/fhttp"
	tlsclient "github.com/bogdanfinn/tls-client"
	"golang.org/x/net/publicsuffix"
)

const browserUserAgent = "Mozilla/5.0 (Windows NT 10.0; Win64; x64; rv:161.0) Gecko/20100101 Firefox/161.0"

func NewBrowserClient() (tlsclient.HttpClient, error) {
	return tlsclient.NewHttpClient(tlsclient.NewNoopLogger(), tlsclient.WithClientProfile(Firefox161Profile()), tlsclient.WithTimeoutSeconds(0), tlsclient.WithCookieJar(tlsclient.NewCookieJar()), tlsclient.WithCustomRedirectFunc(browserRedirect))
}

func GetImageBrowserHeaders(request *http.Request) http.Header {
	referer := request.Header.Get("Referer")
	site := "none"

	if referer != "" {
		site = browserFetchSite(request.URL, referer)
	}

	headers := http.Header{
		"User-Agent":      {browserUserAgent},
		"Accept":          {"image/avif,image/jxl,image/webp,image/png,image/svg+xml,image/*;q=0.8,*/*;q=0.5"},
		"Accept-Language": {"en-US,en;q=0.9"},
		"Accept-Encoding": {"gzip, deflate, br, zstd"},
		"Dnt":             {"1"},
		"Sec-Gpc":         {"1"},
		"Connection":      {"keep-alive"},
		"Sec-Fetch-Dest":  {"image"},
		"Sec-Fetch-Mode":  {"no-cors"},
		"Sec-Fetch-Site":  {site},
		"Priority":        {"u=5, i"},
		"Pragma":          {"no-cache"},
		"Cache-Control":   {"no-cache"},

		http.HeaderOrderKey: {"host", "user-agent", "accept", "accept-language", "accept-encoding", "referer", "dnt", "sec-gpc", "connection", "sec-fetch-dest", "sec-fetch-mode", "sec-fetch-site", "priority", "pragma", "cache-control", "cookie"},
	}

	if referer != "" {
		headers.Set("Referer", referer)
	}

	return headers
}

func browserRedirect(request *http.Request, previous []*http.Request) error {
	if len(previous) >= 10 {
		return errors.New("stopped after 10 redirects")
	}

	err := validateURL(request.URL)
	if err != nil {
		return err
	}

	var source *url.URL

	referer := previous[len(previous)-1].Referer()
	if referer != "" {
		source, err = url.Parse(referer)
		if err != nil {
			return err
		}
	}

	request.Header.Set("Referer", browserReferer(request.URL, source))
	request.Header = GetImageBrowserHeaders(request)

	return nil
}

func browserReferer(target, source *url.URL) string {
	if source == nil || source.Scheme == "https" && target.Scheme == "http" {
		return ""
	}

	referer := *source
	referer.User = nil
	referer.Fragment = ""
	referer.RawFragment = ""

	if !strings.EqualFold(target.Host, source.Host) || target.Scheme != source.Scheme {
		referer.Path = "/"
		referer.RawPath = ""
		referer.RawQuery = ""
		referer.ForceQuery = false
	}

	return referer.String()
}

func browserFetchSite(target *url.URL, referer string) string {
	source, err := url.Parse(referer)
	if err != nil || source.Host == "" || !strings.EqualFold(target.Scheme, source.Scheme) {
		return "cross-site"
	}

	targetHost := strings.ToLower(target.Hostname())
	sourceHost := strings.ToLower(source.Hostname())

	if targetHost == sourceHost {
		if browserURLPort(target) == browserURLPort(source) {
			return "same-origin"
		}

		return "same-site"
	}

	_, targetIPError := netip.ParseAddr(targetHost)
	_, sourceIPError := netip.ParseAddr(sourceHost)

	if targetIPError == nil || sourceIPError == nil {
		return "cross-site"
	}

	targetSite, targetErr := publicsuffix.EffectiveTLDPlusOne(targetHost)
	sourceSite, sourceErr := publicsuffix.EffectiveTLDPlusOne(sourceHost)

	if targetErr == nil && sourceErr == nil && targetSite == sourceSite {
		return "same-site"
	}

	return "cross-site"
}

func browserURLPort(uri *url.URL) string {
	port := uri.Port()
	if port != "" {
		return port
	}

	if strings.EqualFold(uri.Scheme, "https") {
		return "443"
	}

	return "80"
}
