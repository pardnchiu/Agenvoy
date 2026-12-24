package toolAdapter

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net"
	"net/http"
	"net/textproto"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/pardnchiu/go-pkg/utils/msg"

	"github.com/pardnchiu/agenvoy/configs"
	"github.com/pardnchiu/agenvoy/internal/filesystem"
	toolsfileboundary "github.com/pardnchiu/agenvoy/internal/tools/file/boundary"
	"github.com/pardnchiu/agenvoy/internal/utils"
)

type httpResponse struct {
	StatusCode int               `json:"status_code"`
	Headers    map[string]string `json:"headers"`
	Body       string            `json:"body"`
}

var httpMethods = []string{
	"GET", "POST", "PUT", "DELETE", "PATCH",
}

func sendHTTPRequest(ctx context.Context, sessionID, workDir, api, method string, headers map[string]string, body map[string]any, contentType string, timeout int) (string, error) {
	if api == "" {
		return "", msg.New(msg.Invalid, "url", "required")
	}
	if err := checkSSRF(api); err != nil {
		return "", err
	}
	if ctx == nil {
		ctx = context.Background()
	}

	if method == "" {
		method = "GET"
	}
	method = strings.ToUpper(method)

	if !slices.Contains(httpMethods, method) {
		return "", msg.New(msg.Invalid, "method", "unsupported %s", method)
	}

	if contentType == "" {
		contentType = "json"
	}

	if timeout <= 0 {
		timeout = 60
	} else if timeout > 300 {
		timeout = 300
	}

	reqCtx, cancel := context.WithTimeout(ctx, time.Duration(timeout)*time.Second)
	defer cancel()

	var req *http.Request
	var err error

	switch method {
	case "GET", "DELETE":
		req, err = http.NewRequestWithContext(reqCtx, method, api, nil)
		if err != nil {
			return "", msg.Wrap(msg.Invalid, "http: NewRequestWithContext", "", err)
		}

	case "POST", "PUT", "PATCH":
		switch contentType {
		case "form":
			requestBody := url.Values{}
			for k, v := range body {
				requestBody.Set(k, fmt.Sprint(v))
			}

			req, err = http.NewRequestWithContext(reqCtx, method, api, strings.NewReader(requestBody.Encode()))
			if err != nil {
				return "", msg.Wrap(msg.Invalid, "http: NewRequestWithContext", "", err)
			}
			req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

		case "multipart":
			buf, ct, err := buildMultipart(sessionID, toolsfileboundary.BaseDir(workDir), body)
			if err != nil {
				return "", msg.Trace("buildMultipart", "", err)
			}
			req, err = http.NewRequestWithContext(reqCtx, method, api, buf)
			if err != nil {
				return "", msg.Wrap(msg.Invalid, "http: NewRequestWithContext", "", err)
			}
			req.Header.Set("Content-Type", ct)

		default:
			requestBody, err := json.Marshal(body)
			if err != nil {
				return "", msg.Wrap(msg.Invalid, "json: Marshal", "body", err)
			}

			req, err = http.NewRequestWithContext(reqCtx, method, api, strings.NewReader(string(requestBody)))
			if err != nil {
				return "", msg.Wrap(msg.Invalid, "http: NewRequestWithContext", "", err)
			}
			req.Header.Set("Content-Type", "application/json")
		}
	}

	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", configs.APP_NAME)

	for k, v := range headers {
		req.Header.Set(k, v)
	}

	client := newSSRFClient(time.Duration(timeout) * time.Second)
	resp, err := client.Do(req)
	if err != nil {
		return "", msg.Wrap(msg.Upstream, "http: Client.Do", api, err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(io.LimitReader(resp.Body, 2<<20))
	if err != nil {
		return "", msg.Wrap(msg.Upstream, "io: ReadAll", api, err)
	}

	respHeaders := make(map[string]string)
	for k, v := range resp.Header {
		if len(v) > 0 {
			respHeaders[k] = v[0]
		}
	}

	result := httpResponse{
		StatusCode: resp.StatusCode,
		Headers:    respHeaders,
		Body:       string(respBody),
	}

	output, err := utils.MarshalPlain(result)
	if err != nil {
		return "", msg.Wrap(msg.Internal, "utils: MarshalPlain", "", err)
	}

	return string(output), nil
}

// NOTE: 傳入路徑用於檢查
func buildMultipart(sessionID, baseDir string, body map[string]any) (*bytes.Buffer, string, error) {
	var buf bytes.Buffer
	w := multipart.NewWriter(&buf)

	if fields, ok := body["fields"].(map[string]any); ok {
		for k, v := range fields {
			if err := w.WriteField(k, fmt.Sprint(v)); err != nil {
				return nil, "", msg.Wrap(msg.Internal, "multipart: WriteField", k, err)
			}
		}
	}

	if files, ok := body["files"].([]any); ok {
		for i, f := range files {
			fmap, ok := f.(map[string]any)
			if !ok {
				return nil, "", msg.New(msg.Invalid, "files", "[%d] is not an object", i)
			}
			name, _ := fmap["name"].(string)
			path, _ := fmap["path"].(string)
			if name == "" || path == "" {
				return nil, "", msg.New(msg.Invalid, "files", "[%d] requires name and path", i)
			}
			ct, _ := fmap["content_type"].(string)
			if ct == "" {
				ct = "application/octet-stream"
			}

			// NOTE: 敏感路徑需經使用者核准
			absPath, err := toolsfileboundary.ResolveRead(sessionID, baseDir, path)
			if err != nil {
				return nil, "", err
			}

			file, err := os.Open(absPath)
			if err != nil {
				return nil, "", msg.Wrap(msg.Internal, "os: Open", path, err)
			}

			h := make(textproto.MIMEHeader)
			h.Set("Content-Disposition", fmt.Sprintf(`form-data; name=%q; filename=%q`, name, filepath.Base(path)))
			h.Set("Content-Type", ct)

			part, err := w.CreatePart(h)
			if err != nil {
				_ = file.Close()
				return nil, "", msg.Wrap(msg.Internal, "multipart: CreatePart", name, err)
			}
			if _, err := io.Copy(part, file); err != nil {
				_ = file.Close()
				return nil, "", msg.Wrap(msg.Internal, "io: Copy", path, err)
			}
			_ = file.Close()
		}
	}

	if err := w.Close(); err != nil {
		return nil, "", msg.Wrap(msg.Internal, "multipart: Writer.Close", "", err)
	}

	return &buf, w.FormDataContentType(), nil
}

var privateNets = []net.IPNet{
	{IP: net.IP{10, 0, 0, 0}, Mask: net.CIDRMask(8, 32)},
	{IP: net.IP{100, 64, 0, 0}, Mask: net.CIDRMask(10, 32)},
	{IP: net.IP{172, 16, 0, 0}, Mask: net.CIDRMask(12, 32)},
	{IP: net.IP{192, 168, 0, 0}, Mask: net.CIDRMask(16, 32)},
	{IP: net.IP{169, 254, 0, 0}, Mask: net.CIDRMask(16, 32)},
	{IP: net.IPv4(127, 0, 0, 0), Mask: net.CIDRMask(8, 32)},
	{IP: net.ParseIP("::1"), Mask: net.CIDRMask(128, 128)},
	{IP: net.ParseIP("fe80::"), Mask: net.CIDRMask(10, 128)},
	{IP: net.ParseIP("fc00::"), Mask: net.CIDRMask(7, 128)},
}

func checkSSRF(rawURL string) error {
	u, err := url.Parse(rawURL)
	if err != nil {
		return msg.Wrap(msg.Invalid, "url: Parse", "", err)
	}
	host := u.Hostname()
	if host == "" {
		return msg.New(msg.Invalid, "url", "no host")
	}
	if strings.EqualFold(u.Scheme, "file") || strings.EqualFold(u.Scheme, "ftp") {
		return msg.New(msg.Denied, "scheme", "%q not allowed", u.Scheme)
	}
	if slices.Contains(filesystem.NetWhiteList, strings.ToLower(host)) {
		return nil
	}

	ips, err := net.LookupIP(host)
	if err != nil {
		return msg.Wrap(msg.Unavailable, "net: LookupIP", host, err)
	}
	for _, ip := range ips {
		if err := checkIP(host, ip); err != nil {
			return err
		}
	}
	return nil
}

func checkIP(host string, ip net.IP) error {
	if ip.IsLoopback() || ip.IsLinkLocalUnicast() || ip.IsLinkLocalMulticast() || ip.IsUnspecified() {
		return msg.New(msg.Denied, "host", "%q resolves to non-routable address %s", host, ip)
	}
	for _, pn := range privateNets {
		if pn.Contains(ip) {
			return msg.New(msg.Denied, "host", "%q resolves to private address %s", host, ip)
		}
	}
	return nil
}

func newSSRFClient(timeout time.Duration) *http.Client {
	dialer := &net.Dialer{Timeout: 30 * time.Second}
	transport := http.DefaultTransport.(*http.Transport).Clone()
	transport.DialContext = func(ctx context.Context, network, addr string) (net.Conn, error) {
		host, port, err := net.SplitHostPort(addr)
		if err != nil {
			return nil, msg.Wrap(msg.Invalid, "net: SplitHostPort", addr, err)
		}
		if slices.Contains(filesystem.NetWhiteList, strings.ToLower(host)) {
			return dialer.DialContext(ctx, network, addr)
		}
		addrs, err := net.DefaultResolver.LookupIPAddr(ctx, host)
		if err != nil {
			return nil, msg.Wrap(msg.Unavailable, "net: LookupIPAddr", host, err)
		}
		for _, one := range addrs {
			if err := checkIP(host, one.IP); err != nil {
				return nil, err
			}
		}
		var lastErr error
		for _, one := range addrs {
			conn, err := dialer.DialContext(ctx, network, net.JoinHostPort(one.IP.String(), port))
			if err == nil {
				return conn, nil
			}
			lastErr = err
		}
		if lastErr == nil {
			return nil, msg.New(msg.Unavailable, "host", "%q resolves to no address", host)
		}
		return nil, lastErr
	}
	return &http.Client{
		Timeout:   timeout,
		Transport: transport,
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			if len(via) >= 10 {
				return msg.New(msg.Limit, "redirect", "stopped after 10 redirects")
			}
			return checkSSRF(req.URL.String())
		},
	}
}
