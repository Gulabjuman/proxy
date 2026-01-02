package proxy

import (
	"bytes"
	"crypto/tls"
	"log"
	"net/http"
	"net/url"
	"strings"
	"time"
)

type ProxyServer struct {
	TargetURL *url.URL
	Rewriter  func([]byte) []byte
}

func NewProxyServer(target string, insecureSkipVerify bool) (*ProxyServer, error) {
	parsedURL, err := url.Parse(target)
	if err != nil {
		return nil, err
	}

	proxy := http.ReverseProxy{
		Target: parsedURL,
		// Advanced Transport Configuration
		Transport: &http.Transport{
			Proxy: http.ProxyFromEnvironment,
			// Connection Pooling
			MaxIdleConnsPerHost: 100,
			IdleConnTimeout:     90 * time.Second,
			DisableKeepAlives:   false,
			// TLS Configuration
			TLSHandshakeTimeout:   10 * time.Second,
			ExpectContinueTimeout: 1 * time.Second,
			// Force HTTP/2 (Requires TLS)
			// ForceAttemptHTTP2: true,
			TLSClientConfig: &tls.Config{
				InsecureSkipVerify: insecureSkipVerify,
			},
		},
	}

	return &ProxyServer{
		TargetURL: parsedURL,
		Rewriter:  RewriteHTML,
	}, nil
}

// ServeHTTP handles the proxying logic
func (p *ProxyServer) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	// Header Spoofing / Fixing
	r.Header.Set("X-Forwarded-Host", r.Host)
	r.Header.Set("X-Forwarded-Proto", r.URL.Scheme)

	// Handle Cookies (Session persistence)
	var cookies []string
	for _, c := range r.Cookies() {
		cookies = append(cookies, c.String())
	}
	r.Header.Add("Cookie", strings.Join(cookies, "; "))

	// Inject custom headers for target specific logic (e.g., Instagram/GitHub specific signatures)
	p.injectTargetSpecificHeaders(r)

	// Logging
	log.Printf("PROXY: %s %s", r.Method, r.URL.String())

	// Perform Proxy
	// Note: ModifyResponse is complex with buffering.
	// For simplicity in this architecture, we rely on the 'Rewriter' concept applied via a response wrapper if needed.
	// However, standard ReverseProxy requires setting ModifyResponse to a function.

	// We will use a ResponseRecorder wrapper to capture and rewrite the body.
	// This is memory intensive but necessary for text rewriting.
	recorder := &responseRecorder{w: w}

	proxy := http.ReverseProxy{
		Target:    p.TargetURL,
		Transport: http.Transport{ /* ... same as above ... */ },
		ModifyResponse: func(resp *http.Response) error {
			p.Rewriter(resp) // Apply rewriting logic here
			return nil
		},
	}

	proxy.ServeHTTP(recorder, r)
}

// Advanced Header Injection
func (p *ProxyServer) injectTargetSpecificHeaders(r *http.Request) {
	// Example: Instagram specific headers
	if strings.Contains(p.TargetURL.Host, "instagram.com") {
		r.Header.Set("X-Instagram-AJAX", "1007901666")
	}
}

type responseRecorder struct {
	w      http.ResponseWriter
	status int
	header http.Header
	body   bytes.Buffer
}

func (r *responseRecorder) Header() http.Header {
	return r.header
}

func (r *responseRecorder) Write(b []byte) (int, error) {
	return r.body.Write(b)
}

func (r *responseRecorder) WriteHeader(statusCode int) {
	r.status = statusCode
}
