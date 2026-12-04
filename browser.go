package main

import (
	"net/netip"
	"net/url"
	"strings"

	http "github.com/bogdanfinn/fhttp"
	tlsclient "github.com/bogdanfinn/tls-client"
	"golang.org/x/net/publicsuffix"
)

const browserUserAgent = "Mozilla/5.0 (Windows NT 10.0; Win64; x64; rv:161.0) Gecko/20100101 Firefox/161.0"

func NewBrowserClient() (tlsclient.HttpClient, error) {
	return tlsclient.NewHttpClient(
		tlsclient.NewNoopLogger(),
		tlsclient.WithClientProfile(Firefox161Profile()),
		tlsclient.WithTimeoutSeconds(10),
	)
}

func GetImageBrowserHeaders(request *http.Request) http.Header {
	return http.Header{
		"User-Agent":                {browserUserAgent},
		"Accept":                    {"image/avif,image/jxl,image/webp,image/png,image/svg+xml,image/*;q=0.8,*/*;q=0.5"},
		"Accept-Language":           {"en-US,en;q=0.9"},
		"Accept-Encoding":           {"gzip, deflate, br, zstd"},
		"Dnt":                       {"1"},
		"Sec-Gpc":                   {"1"},
		"Connection":                {"keep-alive"},
		"Upgrade-Insecure-Requests": {"1"},
		"Sec-Fetch-Dest":            {"image"},
		"Sec-Fetch-Mode":            {"no-cors"},
		"Sec-Fetch-Site":            {"same-origin"},
		"Sec-Fetch-User":            {"?1"},
		"Priority":                  {"u=4, i"},
		"Pragma":                    {"no-cache"},
		"Cache-Control":             {"no-cache"},

		http.HeaderOrderKey: {"host", "user-agent", "accept", "accept-language", "accept-encoding", "content-type", "content-length", "referer", "dnt", "sec-gpc", "connection", "upgrade-insecure-requests", "sec-fetch-dest", "sec-fetch-mode", "sec-fetch-site", "sec-fetch-user", "priority", "pragma", "cache-control", "cookie"},
	}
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
