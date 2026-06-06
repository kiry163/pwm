package sync

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"path"
	"strconv"
	"strings"
)

type Provider interface {
	Stat(ctx context.Context, remotePath string) (RemoteInfo, error)
	Download(ctx context.Context, remotePath string) ([]byte, RemoteInfo, error)
	Upload(ctx context.Context, remotePath string, data []byte) (RemoteInfo, error)
}

type WebDAVProvider struct {
	baseURL  string
	username string
	password string
	client   *http.Client
}

func NewWebDAVProvider(baseURL, username, password string) *WebDAVProvider {
	return &WebDAVProvider{
		baseURL:  baseURL,
		username: username,
		password: password,
		client:   http.DefaultClient,
	}
}

func (p *WebDAVProvider) Stat(ctx context.Context, remotePath string) (RemoteInfo, error) {
	req, err := p.newRequest(ctx, http.MethodHead, remotePath, nil)
	if err != nil {
		return RemoteInfo{}, err
	}
	resp, err := p.client.Do(req)
	if err != nil {
		return RemoteInfo{}, err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return RemoteInfo{}, fmt.Errorf("webdav stat failed: %s", resp.Status)
	}
	return remoteInfoFromHeaders(resp.Header), nil
}

func (p *WebDAVProvider) Download(ctx context.Context, remotePath string) ([]byte, RemoteInfo, error) {
	req, err := p.newRequest(ctx, http.MethodGet, remotePath, nil)
	if err != nil {
		return nil, RemoteInfo{}, err
	}
	resp, err := p.client.Do(req)
	if err != nil {
		return nil, RemoteInfo{}, err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, RemoteInfo{}, fmt.Errorf("webdav download failed: %s", resp.Status)
	}
	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, RemoteInfo{}, err
	}
	return data, remoteInfoFromHeaders(resp.Header), nil
}

func (p *WebDAVProvider) Upload(ctx context.Context, remotePath string, data []byte) (RemoteInfo, error) {
	req, err := p.newRequest(ctx, http.MethodPut, remotePath, bytes.NewReader(data))
	if err != nil {
		return RemoteInfo{}, err
	}
	resp, err := p.client.Do(req)
	if err != nil {
		return RemoteInfo{}, err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return RemoteInfo{}, fmt.Errorf("webdav upload failed: %s", resp.Status)
	}
	return remoteInfoFromHeaders(resp.Header), nil
}

func (p *WebDAVProvider) newRequest(ctx context.Context, method, remotePath string, body io.Reader) (*http.Request, error) {
	u, err := joinURLPath(p.baseURL, remotePath)
	if err != nil {
		return nil, err
	}
	req, err := http.NewRequestWithContext(ctx, method, u, body)
	if err != nil {
		return nil, err
	}
	req.SetBasicAuth(p.username, p.password)
	return req, nil
}

func joinURLPath(base, remotePath string) (string, error) {
	u, err := url.Parse(base)
	if err != nil {
		return "", err
	}
	u.Path = path.Join(u.Path, strings.TrimPrefix(remotePath, "/"))
	return u.String(), nil
}

func remoteInfoFromHeaders(header http.Header) RemoteInfo {
	info := RemoteInfo{
		ETag:         header.Get("ETag"),
		LastModified: header.Get("Last-Modified"),
	}
	if size, err := strconv.ParseInt(header.Get("Content-Length"), 10, 64); err == nil {
		info.Size = size
	}
	return info
}
