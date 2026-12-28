// Package httpapi is the HTTP client every app client builds on. It signs
// requests for each app's auth scheme, refuses loopback, link-local and cloud
// metadata addresses, and reports what an app answered as an *APIError.
package httpapi

import (
	"bytes"
	"cmp"
	"context"
	"crypto/tls"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/cookiejar"
	"net/url"
	"slices"
	"strings"
	"time"

	"github.com/kyleseneker/arrchitect/internal/failure"
	"github.com/kyleseneker/arrchitect/internal/metrics"
	"github.com/kyleseneker/arrchitect/internal/secrets"
)

const outcomeError = "error"

// APIError represents a non-2xx HTTP response from a target app. Error()
// carries the status code and the reason the app gave, with any secret the
// operator read removed, so it can go in a status condition. Body contains the
// full response for debug logging.
type APIError struct {
	StatusCode int
	Body       []byte
}

func (e *APIError) Error() string {
	if detail := apiErrorDetail(e.Body); detail != "" {
		return fmt.Sprintf("API request failed with status %d: %s", e.StatusCode, detail)
	}
	return fmt.Sprintf("API request failed with status %d", e.StatusCode)
}

// DetailedMessage returns the status code and full response body for debug logging.
func (e *APIError) DetailedMessage() string {
	return fmt.Sprintf("API returned %d: %s", e.StatusCode, secrets.Redact(string(e.Body)))
}

// RefusedError is an app declining a request it understood, from an app that
// answers a refusal with a successful status and gives the reason in the body.
type RefusedError struct {
	Reason string
}

func (e *RefusedError) Error() string { return e.Reason }

// maxErrorDetail caps the app's reason in an error.
const maxErrorDetail = 300

// apiErrorDetail is the reason an app gave in an error response: each
// validation failure as property: message, never the value it rejected; a JSON
// message; or short plain text. A web page gives none.
func apiErrorDetail(body []byte) string {
	var detail string
	var failures []struct {
		PropertyName string `json:"propertyName"`
		ErrorMessage string `json:"errorMessage"`
	}
	var reply struct {
		Message string `json:"message"`
		Title   string `json:"title"`
		Detail  string `json:"detail"`
	}
	text := strings.TrimSpace(string(body))
	switch {
	case json.Unmarshal(body, &failures) == nil:
		var parts []string
		for _, f := range failures {
			part := f.ErrorMessage
			if f.PropertyName != "" {
				part = f.PropertyName + ": " + part
			}
			if f.ErrorMessage != "" && !slices.Contains(parts, part) {
				parts = append(parts, part)
			}
		}
		detail = strings.Join(parts, "; ")
	case json.Unmarshal(body, &reply) == nil:
		detail = cmp.Or(reply.Message, reply.Detail, reply.Title)
	case text != "" && !strings.HasPrefix(text, "<") && !strings.ContainsAny(text, "\n\r"):
		detail = text
	}
	detail = secrets.Redact(detail)
	if runes := []rune(detail); len(runes) > maxErrorDetail {
		detail = string(runes[:maxErrorDetail]) + "..."
	}
	return detail
}

// HTTPClient is a generic HTTP client that supports all auth strategies.
type HTTPClient struct {
	baseURL    string
	authType   AuthType
	httpClient *http.Client

	// appLabel identifies the target app ("sonarr", "radarr", etc.) for metrics.
	// Defaults to "unknown" if not set via WithAppLabel.
	appLabel string

	// API key auth
	apiKey       string
	apiKeyHeader string // "X-Api-Key", "X-API-KEY", "x-api-key", etc.

	// Plex auth
	plexToken string

	// Cookie auth
	cookieSessionID   string
	cookieSessionName string

	// MediaBrowser auth
	mediaToken string
}

// HTTPClientOption configures an HTTPClient.
type HTTPClientOption func(*HTTPClient)

// secureAgnosticJar keeps the session cookies an app marks Secure. The
// operator reaches an app over plain HTTP inside the cluster while browsers
// reach it over HTTPS through an ingress, and the app sets Secure for the
// browsers; a browser's jar would then drop the operator's session.
type secureAgnosticJar struct{ http.CookieJar }

func (j secureAgnosticJar) SetCookies(u *url.URL, cookies []*http.Cookie) {
	kept := make([]*http.Cookie, 0, len(cookies))
	for _, c := range cookies {
		c := *c
		c.Secure = false
		kept = append(kept, &c)
	}
	j.CookieJar.SetCookies(u, kept)
}

// NewHTTPClient creates a new HTTPClient with the given auth type.
// Returns an error if the URL scheme is not http/https.
func NewHTTPClient(baseURL string, authType AuthType, opts ...HTTPClientOption) (*HTTPClient, error) {
	if err := validateBaseURL(baseURL); err != nil {
		return nil, failure.InvalidConfig.Wrap(err)
	}

	jar, err := cookiejar.New(nil)
	if err != nil {
		return nil, fmt.Errorf("creating cookie jar: %w", err)
	}
	c := &HTTPClient{
		baseURL:      strings.TrimRight(baseURL, "/"),
		authType:     authType,
		apiKeyHeader: "X-Api-Key",
		appLabel:     "unknown",
		httpClient: &http.Client{
			Timeout:       30 * time.Second,
			Jar:           secureAgnosticJar{jar},
			Transport:     newHTTPTransport(nil),
			CheckRedirect: sameHostRedirects,
		},
	}
	for _, opt := range opts {
		opt(c)
	}
	return c, nil
}

// validateBaseURL checks that the URL is well-formed and uses an allowed scheme.
func validateBaseURL(rawURL string) error {
	u, err := url.Parse(rawURL)
	if err != nil {
		return fmt.Errorf("invalid URL %q: %w", rawURL, err)
	}
	switch u.Scheme {
	case "http", "https":
	default:
		return fmt.Errorf("URL scheme %q is not allowed (must be http or https)", u.Scheme)
	}
	if u.Host == "" {
		return fmt.Errorf("URL %q has no host", rawURL)
	}
	return nil
}

// ssrfSafeDialContext resolves the host and blocks connections to loopback,
// link-local, unspecified and cloud metadata addresses.
func ssrfSafeDialContext(ctx context.Context, network, addr string) (net.Conn, error) {
	host, port, err := net.SplitHostPort(addr)
	if err != nil {
		return nil, err
	}

	ips, err := net.DefaultResolver.LookupIPAddr(ctx, host)
	if err != nil {
		return nil, err
	}

	dialer := &net.Dialer{Timeout: 10 * time.Second}
	var allowed int
	var lastErr error
	for _, ip := range ips {
		if isBlockedIP(ip.IP) {
			continue
		}
		allowed++
		conn, err := dialer.DialContext(ctx, network, net.JoinHostPort(ip.String(), port))
		if err == nil {
			return conn, nil
		}
		lastErr = err
	}

	// Distinguish "every address was blocked" from "the dial failed", which are
	// very different problems to chase.
	if allowed == 0 {
		return nil, failure.InvalidConfig.Errorf("no allowed IP addresses for host %q (blocked: loopback, link-local, unspecified, cloud metadata)", host)
	}
	return nil, fmt.Errorf("dialing %s: %w", addr, lastErr)
}

// blockedCIDRs contains network ranges that the operator must never connect to.
var blockedCIDRs = func() []*net.IPNet {
	cidrs := []string{
		"0.0.0.0/8",          // unspecified, reaches the local host
		"127.0.0.0/8",        // loopback
		"169.254.0.0/16",     // link-local, most cloud metadata
		"100.100.100.200/32", // Alibaba Cloud metadata
		"::/128",             // IPv6 unspecified
		"::1/128",            // IPv6 loopback
		"fe80::/10",          // IPv6 link-local
		"fd00:ec2::254/128",  // AWS IPv6 metadata
	}
	nets := make([]*net.IPNet, 0, len(cidrs))
	for _, c := range cidrs {
		_, n, _ := net.ParseCIDR(c)
		nets = append(nets, n)
	}
	return nets
}()

func isBlockedIP(ip net.IP) bool {
	for _, n := range blockedCIDRs {
		if n.Contains(ip) {
			return true
		}
	}
	return false
}

// WithTLSConfig sets custom TLS configuration on the HTTP transport.
func WithTLSConfig(tlsCfg *tls.Config) HTTPClientOption {
	return func(c *HTTPClient) {
		if tlsCfg != nil {
			c.httpClient.Transport = newHTTPTransport(tlsCfg)
		}
	}
}

// sameHostRedirects follows a redirect only within the app's host, since Go
// forwards headers such as X-Api-Key to any host a redirect names. It also
// refuses one that would change the method: Go follows a 301, 302 or 303 on a
// write as a GET, which would read as the write succeeding.
func sameHostRedirects(req *http.Request, via []*http.Request) error {
	if len(via) >= 10 {
		return errors.New("stopped after 10 redirects")
	}
	if req.URL.Hostname() != via[0].URL.Hostname() {
		return failure.InvalidConfig.Errorf("refusing a redirect to another host, %s", req.URL.Host)
	}
	if req.Method != via[0].Method {
		return failure.InvalidConfig.Errorf("refusing a redirect that turns %s %s into a %s; use the URL the app answers on",
			via[0].Method, via[0].URL.Path, req.Method)
	}
	return nil
}

// WithDisableRedirect prevents the HTTP client from following redirects.
// Used by qBittorrent to capture the SID cookie before redirect.
func WithDisableRedirect() HTTPClientOption {
	return func(c *HTTPClient) {
		c.httpClient.CheckRedirect = func(req *http.Request, via []*http.Request) error {
			return http.ErrUseLastResponse
		}
	}
}

func WithAPIKey(key string) HTTPClientOption {
	return func(c *HTTPClient) { c.apiKey = key }
}

func WithAPIKeyHeader(header string) HTTPClientOption {
	return func(c *HTTPClient) { c.apiKeyHeader = header }
}

func WithPlexToken(token string) HTTPClientOption {
	return func(c *HTTPClient) { c.plexToken = token }
}

// WithTimeout overrides the default request timeout. Apps that accept large
// payloads need longer than the default.
func WithTimeout(d time.Duration) HTTPClientOption {
	return func(c *HTTPClient) { c.httpClient.Timeout = d }
}

// WithTransport overrides the default HTTP transport.
// Useful for testing with httptest servers that listen on localhost.
func WithTransport(rt http.RoundTripper) HTTPClientOption {
	return func(c *HTTPClient) { c.httpClient.Transport = rt }
}

// WithAppLabel sets the app identifier ("sonarr", "radarr", etc.) used as
// a label on custom Prometheus metrics.
func WithAppLabel(app string) HTTPClientOption {
	return func(c *HTTPClient) { c.appLabel = app }
}

// BaseURL is the app's address the client was built for.
func (c *HTTPClient) BaseURL() string {
	return c.baseURL
}

// AppLabel returns the app identifier used for metrics labeling.
func (c *HTTPClient) AppLabel() string {
	return c.appLabel
}

var appNames = map[string]string{
	"autobrr": "Autobrr", "bazarr": "Bazarr", "flaresolverr": "FlareSolverr", "jellyfin": "Jellyfin",
	"lidarr": "Lidarr", "maintainerr": "Maintainerr", "plex": "Plex", "prowlarr": "Prowlarr",
	"qbittorrent": "qBittorrent", "radarr": "Radarr", "readarr": "Readarr", "sabnzbd": "SABnzbd",
	"seerr": "Seerr", "sonarr": "Sonarr", "tautulli": "Tautulli", "tdarr": "Tdarr",
}

// AppName is the name an app goes by, for messages, given its app label.
func AppName(label string) string {
	if name, ok := appNames[label]; ok {
		return name
	}
	return label
}

// SetMediaToken updates the MediaBrowser token after authentication.
func (c *HTTPClient) SetMediaToken(token string) {
	c.mediaToken = token
}

// SetAPIKey updates the API key.
func (c *HTTPClient) SetAPIKey(key string) {
	c.apiKey = key
}

// SetCookieSession sets the session cookie under a specific name.
func (c *HTTPClient) SetCookieSession(name, value string) {
	c.cookieSessionName = name
	c.cookieSessionID = value
}

// CookieValuePrefix returns the name and value of the first cookie whose name starts with prefix.
func (c *HTTPClient) CookieValuePrefix(prefix string) (string, string) {
	u, err := url.Parse(c.baseURL)
	if err != nil {
		return "", ""
	}
	for _, cookie := range c.httpClient.Jar.Cookies(u) {
		if strings.HasPrefix(cookie.Name, prefix) {
			return cookie.Name, cookie.Value
		}
	}
	return "", ""
}

// CookieValue returns the value of the named cookie from the cookie jar for the client's base URL.
// Returns an empty string if the cookie is not found.
func (c *HTTPClient) CookieValue(name string) string {
	u, err := url.Parse(c.baseURL)
	if err != nil {
		return ""
	}
	for _, cookie := range c.httpClient.Jar.Cookies(u) {
		if cookie.Name == name {
			return cookie.Value
		}
	}
	return ""
}

// maxResponseBytes caps what the operator reads from an app, far above any
// listing it asks for, so a misbehaving endpoint can't exhaust its memory.
const maxResponseBytes = 32 << 20

// DoRaw executes an HTTP request with a raw body and explicit content type.
// This is the low-level method that all other request methods build on.
// It records request latency and error metrics labeled with the client's appLabel.
func (c *HTTPClient) DoRaw(ctx context.Context, method, path string, body io.Reader, contentType string) ([]byte, error) {
	start := time.Now()
	outcome := "success"
	defer func() {
		metrics.AppAPIRequestDuration.WithLabelValues(c.appLabel, method, outcome).Observe(time.Since(start).Seconds())
	}()

	req, err := http.NewRequestWithContext(ctx, method, c.baseURL+path, body)
	if err != nil {
		outcome = outcomeError
		return nil, fmt.Errorf("creating request: %w", withoutQuery(err))
	}

	if contentType != "" {
		req.Header.Set("Content-Type", contentType)
	}
	c.applyAuth(req)
	if err := checkHeaders(req.Header); err != nil {
		outcome = outcomeError
		return nil, err
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		outcome = outcomeError
		metrics.AppAPIErrorsTotal.WithLabelValues(c.appLabel, "network").Inc()
		return nil, transportFailure(fmt.Errorf("executing request: %w", withoutQuery(err)))
	}
	defer func() { _ = resp.Body.Close() }()

	respBody, err := io.ReadAll(io.LimitReader(resp.Body, maxResponseBytes+1))
	if err != nil {
		outcome = outcomeError
		return nil, failure.Unreachable.Errorf("reading response: %w", err)
	}
	if len(respBody) > maxResponseBytes {
		outcome = outcomeError
		endpoint, _, _ := strings.Cut(path, "?")
		return nil, fmt.Errorf("response from %s is larger than %d MiB", endpoint, maxResponseBytes>>20)
	}

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		outcome = outcomeError
		metrics.AppAPIErrorsTotal.WithLabelValues(c.appLabel, fmt.Sprintf("%dxx", resp.StatusCode/100)).Inc()
		return nil, statusFailure(&APIError{StatusCode: resp.StatusCode, Body: respBody})
	}

	return respBody, nil
}

// withoutQuery drops the query from the URL a failed request's error names.
// Some apps take a credential there, and the error can reach a status or a log.
func withoutQuery(err error) error {
	if urlErr, ok := errors.AsType[*url.Error](err); ok {
		urlErr.URL, _, _ = strings.Cut(urlErr.URL, "?")
	}
	return err
}

// transportFailure marks a request that got no answer. A certificate the
// operator can't verify, or an address it refuses, is the URL or TLS settings,
// which no retry fixes. Anything else is the app being unreachable.
func transportFailure(err error) error {
	if failure.KindOf(err) != 0 {
		return err
	}
	if _, ok := errors.AsType[*tls.CertificateVerificationError](err); ok {
		return failure.InvalidConfig.Wrap(err)
	}
	return failure.Unreachable.Wrap(err)
}

// statusFailure marks an app's error answer: refused credentials, or a proxy
// or the app saying it's down. Any other answer is the app refusing the
// request, which carries no kind.
func statusFailure(err *APIError) error {
	switch err.StatusCode {
	case http.StatusUnauthorized, http.StatusForbidden:
		return failure.Unauthorized.Wrap(err)
	case http.StatusBadGateway, http.StatusServiceUnavailable, http.StatusGatewayTimeout:
		return failure.Unreachable.Wrap(err)
	}
	return err
}

// Do executes an HTTP request with a JSON body.
func (c *HTTPClient) Do(ctx context.Context, method, path string, body any) ([]byte, error) {
	var reqBody io.Reader
	if body != nil {
		data, err := json.Marshal(body)
		if err != nil {
			return nil, fmt.Errorf("marshaling body: %w", err)
		}
		reqBody = bytes.NewReader(data)
	}
	return c.DoRaw(ctx, method, path, reqBody, "application/json")
}

// DoForm executes a form-encoded POST request.
func (c *HTTPClient) DoForm(ctx context.Context, path string, form url.Values) ([]byte, error) {
	return c.DoRaw(ctx, http.MethodPost, path, strings.NewReader(form.Encode()), "application/x-www-form-urlencoded")
}

func (c *HTTPClient) applyAuth(req *http.Request) {
	switch c.authType {
	case AuthAPIKey:
		if c.apiKey != "" {
			req.Header.Set(c.apiKeyHeader, c.apiKey)
		}
	case AuthPlexToken:
		if c.plexToken != "" {
			req.Header.Set("X-Plex-Token", c.plexToken)
			req.Header.Set("Accept", "application/json")
			req.Header.Set("X-Plex-Client-Identifier", "arrchitect")
			req.Header.Set("X-Plex-Product", "arrchitect")
			req.Header.Set("X-Plex-Version", "1.0.0")
		}
	case AuthMediaBrowser:
		auth := `MediaBrowser Client="arrchitect", Device="operator", DeviceId="arrchitect-operator", Version="1.0.0"`
		if c.mediaToken != "" {
			auth += fmt.Sprintf(`, Token="%s"`, c.mediaToken)
		}
		req.Header.Set("Authorization", auth)
	case AuthCookie:
		if c.cookieSessionID != "" {
			name := c.cookieSessionName
			if name == "" {
				name = "SID"
			}
			req.AddCookie(&http.Cookie{Name: name, Value: c.cookieSessionID})
		}
	case AuthSession:
		if c.apiKey != "" {
			req.Header.Set("X-Api-Key", c.apiKey)
		}
		// Cookie jar handles session cookies automatically
	}
}

// checkHeaders refuses a credential a header can't hold. Sending it would fail
// before reaching the app, which reads as the app being unreachable. Like
// net/http, it allows a tab and anything outside ASCII.
func checkHeaders(headers http.Header) error {
	for name, values := range headers {
		for _, value := range values {
			if strings.ContainsFunc(value, func(r rune) bool { return r < ' ' && r != '\t' || r == 0x7f }) {
				return failure.InvalidConfig.Errorf(
					"%s can't hold a line break or control character; check the credential for a trailing newline", name)
			}
		}
	}
	return nil
}

// Ping checks the app answers at the given path. A 404 there means the URL
// doesn't lead to the app's API, which no retry fixes.
func (c *HTTPClient) Ping(ctx context.Context, path string) error {
	_, err := c.Do(ctx, http.MethodGet, path, nil)
	if apiErr, ok := errors.AsType[*APIError](err); ok && apiErr.StatusCode == http.StatusNotFound {
		return failure.InvalidConfig.Errorf("no %s API at this URL: GET %s: %w", AppName(c.appLabel), path, err)
	}
	return err
}

// GetJSON fetches a JSON object from the given path.
func (c *HTTPClient) GetJSON(ctx context.Context, path string) (map[string]any, error) {
	data, err := c.Do(ctx, http.MethodGet, path, nil)
	if err != nil {
		return nil, err
	}
	var result map[string]any
	if err := json.Unmarshal(data, &result); err != nil {
		return nil, fmt.Errorf("unmarshaling: %w", err)
	}
	return result, nil
}

// GetJSONList fetches a JSON array from the given path.
func (c *HTTPClient) GetJSONList(ctx context.Context, path string) ([]map[string]any, error) {
	data, err := c.Do(ctx, http.MethodGet, path, nil)
	if err != nil {
		return nil, err
	}
	var result []map[string]any
	if err := json.Unmarshal(data, &result); err != nil {
		return nil, fmt.Errorf("unmarshaling: %w", err)
	}
	return result, nil
}

// PutJSON sends a PUT request with a JSON body.
func (c *HTTPClient) PutJSON(ctx context.Context, path string, body map[string]any) error {
	_, err := c.Do(ctx, http.MethodPut, path, body)
	return err
}

// PostJSON sends a POST request with a JSON body.
func (c *HTTPClient) PostJSON(ctx context.Context, path string, body map[string]any) error {
	_, err := c.Do(ctx, http.MethodPost, path, body)
	return err
}

// Delete sends a DELETE request.
func (c *HTTPClient) Delete(ctx context.Context, path string) error {
	_, err := c.Do(ctx, http.MethodDelete, path, nil)
	return err
}

// AuthType identifies the authentication strategy for an app.
type AuthType int

const (
	// AuthNone applies no authentication headers (FlareSolverr, SABnzbd with key in body).
	AuthNone AuthType = iota
	// AuthAPIKey sends the key in X-Api-Key, or in the header WithAPIKeyHeader names.
	AuthAPIKey
	// AuthCookie uses session-based cookie auth (qBittorrent).
	AuthCookie
	// AuthMediaBrowser uses Jellyfin's MediaBrowser auth header.
	AuthMediaBrowser
	// AuthPlexToken uses X-Plex-Token header.
	AuthPlexToken
	// AuthSession uses cookie jar with optional X-Api-Key fallback (Seerr).
	AuthSession
)

// idleConnTimeout closes a transport's idle connections soon after a pass.
// A client lives for one pass, so a connection left idle longer is never
// reused, and without a timeout it stays open until the app closes it.
const idleConnTimeout = 30 * time.Second

// newHTTPTransport creates an *http.Transport with SSRF protection and optional TLS configuration.
// If tlsCfg is nil, the default TLS settings are used.
func newHTTPTransport(tlsCfg *tls.Config) *http.Transport {
	return &http.Transport{
		DialContext:         ssrfSafeDialContext,
		TLSClientConfig:     tlsCfg,
		TLSHandshakeTimeout: 10 * time.Second,
		IdleConnTimeout:     idleConnTimeout,
	}
}
