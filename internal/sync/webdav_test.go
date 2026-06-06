package sync

import (
	"io"
	"net/http"
	"strings"
	"testing"
)

func TestWebDAVProviderDownloadAndStat(t *testing.T) {
	transport := &recordingTransport{t: t}
	provider := NewWebDAVProvider("https://alist.example.com/dav/", "user", "pass")
	provider.client = &http.Client{Transport: transport}

	info, err := provider.Stat(t.Context(), "/pwm/pwm.dat")
	if err != nil {
		t.Fatalf("Stat() error = %v", err)
	}
	if transport.lastMethod != http.MethodHead {
		t.Fatalf("method = %s, want HEAD", transport.lastMethod)
	}
	if transport.lastURL != "https://alist.example.com/dav/pwm/pwm.dat" {
		t.Fatalf("url = %s", transport.lastURL)
	}
	if info.ETag != "etag-1" || info.Size != 10 {
		t.Fatalf("info = %#v", info)
	}

	data, info, err := provider.Download(t.Context(), "/pwm/pwm.dat")
	if err != nil {
		t.Fatalf("Download() error = %v", err)
	}
	if string(data) != "remote-vault" {
		t.Fatalf("data = %q", data)
	}
	if info.ETag != "etag-1" {
		t.Fatalf("download info = %#v", info)
	}
}

func TestWebDAVProviderUpload(t *testing.T) {
	transport := &recordingTransport{t: t}
	provider := NewWebDAVProvider("https://alist.example.com/dav/", "user", "pass")
	provider.client = &http.Client{Transport: transport}

	info, err := provider.Upload(t.Context(), "/pwm/pwm.dat", []byte("new-vault"))
	if err != nil {
		t.Fatalf("Upload() error = %v", err)
	}
	if transport.lastMethod != http.MethodPut {
		t.Fatalf("method = %s, want PUT", transport.lastMethod)
	}
	if transport.lastBody != "new-vault" {
		t.Fatalf("upload body = %q", transport.lastBody)
	}
	if info.ETag != "etag-2" {
		t.Fatalf("info = %#v", info)
	}
}

type recordingTransport struct {
	t          *testing.T
	lastMethod string
	lastURL    string
	lastBody   string
}

func (rt *recordingTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	rt.lastMethod = req.Method
	rt.lastURL = req.URL.String()

	username, password, ok := req.BasicAuth()
	if !ok || username != "user" || password != "pass" {
		rt.t.Fatalf("missing or invalid basic auth")
	}

	if req.Body != nil {
		body, err := io.ReadAll(req.Body)
		if err != nil {
			rt.t.Fatalf("read body: %v", err)
		}
		rt.lastBody = string(body)
	}

	header := make(http.Header)
	switch req.Method {
	case http.MethodHead:
		header.Set("ETag", "etag-1")
		header.Set("Last-Modified", "Sat, 06 Jun 2026 12:00:00 GMT")
		header.Set("Content-Length", "10")
		return response(http.StatusOK, header, ""), nil
	case http.MethodGet:
		header.Set("ETag", "etag-1")
		header.Set("Last-Modified", "Sat, 06 Jun 2026 12:00:00 GMT")
		return response(http.StatusOK, header, "remote-vault"), nil
	case http.MethodPut:
		header.Set("ETag", "etag-2")
		return response(http.StatusCreated, header, ""), nil
	default:
		return response(http.StatusMethodNotAllowed, header, ""), nil
	}
}

func response(statusCode int, header http.Header, body string) *http.Response {
	return &http.Response{
		StatusCode: statusCode,
		Status:     http.StatusText(statusCode),
		Header:     header,
		Body:       io.NopCloser(strings.NewReader(body)),
	}
}
