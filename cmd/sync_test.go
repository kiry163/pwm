package cmd

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	pvmsync "github.com/kiry163/pwm/internal/sync"
)

func TestDefaultConfigAndSyncStatePaths(t *testing.T) {
	home := t.TempDir()

	if got, want := defaultConfigPath(home), filepath.Join(home, ".config", "pwm", "config.toml"); got != want {
		t.Fatalf("config path = %q, want %q", got, want)
	}
	if got, want := defaultSyncStatePath(home), filepath.Join(home, ".config", "pwm", "sync-state.json"); got != want {
		t.Fatalf("state path = %q, want %q", got, want)
	}
}

func TestRunSyncPushUploadsLocalVaultAndSavesState(t *testing.T) {
	dir := t.TempDir()
	vaultPath := filepath.Join(dir, "pwm.dat")
	statePath := filepath.Join(dir, "sync-state.json")
	if err := os.WriteFile(vaultPath, []byte("local-vault"), 0600); err != nil {
		t.Fatalf("write vault: %v", err)
	}

	provider := &fakeProvider{remote: pvmsync.RemoteInfo{ETag: "etag-2"}}
	var out bytes.Buffer
	err := runSyncPush(context.Background(), syncRuntime{
		vaultPath:  vaultPath,
		statePath:  statePath,
		remotePath: "/pwm/pwm.dat",
		provider:   provider,
		out:        &out,
	})
	if err != nil {
		t.Fatalf("runSyncPush() error = %v", err)
	}
	if string(provider.uploaded) != "local-vault" {
		t.Fatalf("uploaded = %q", provider.uploaded)
	}
	state, err := pvmsync.LoadState(statePath)
	if err != nil {
		t.Fatalf("LoadState() error = %v", err)
	}
	if state.RemoteETag != "etag-2" || state.LocalSHA256 == "" || state.RemoteSHA256 == "" {
		t.Fatalf("state = %#v", state)
	}
	if !strings.Contains(out.String(), "pushed") {
		t.Fatalf("output = %q", out.String())
	}
}

func TestRunSyncPullRefusesConflict(t *testing.T) {
	dir := t.TempDir()
	vaultPath := filepath.Join(dir, "pwm.dat")
	statePath := filepath.Join(dir, "sync-state.json")
	if err := os.WriteFile(vaultPath, []byte("changed-local"), 0600); err != nil {
		t.Fatalf("write vault: %v", err)
	}
	if err := pvmsync.SaveState(statePath, pvmsync.SyncState{
		LocalSHA256:  "old-local",
		RemoteSHA256: hashBytes([]byte("old-remote")),
		RemoteETag:   "old-remote",
	}); err != nil {
		t.Fatalf("save state: %v", err)
	}

	provider := &fakeProvider{remote: pvmsync.RemoteInfo{ETag: "new-remote"}, data: []byte("remote-vault")}
	err := runSyncPull(context.Background(), syncRuntime{
		vaultPath:  vaultPath,
		statePath:  statePath,
		remotePath: "/pwm/pwm.dat",
		provider:   provider,
		out:        &bytes.Buffer{},
	})
	if err == nil || !strings.Contains(err.Error(), "conflict") {
		t.Fatalf("expected conflict error, got %v", err)
	}
}

func TestRunSyncPushRefusesRemoteChange(t *testing.T) {
	dir := t.TempDir()
	vaultPath := filepath.Join(dir, "pwm.dat")
	statePath := filepath.Join(dir, "sync-state.json")
	if err := os.WriteFile(vaultPath, []byte("same-local"), 0600); err != nil {
		t.Fatalf("write vault: %v", err)
	}
	localSHA, err := pvmsync.FileSHA256(vaultPath)
	if err != nil {
		t.Fatalf("hash vault: %v", err)
	}
	if err := pvmsync.SaveState(statePath, pvmsync.SyncState{
		LocalSHA256:  localSHA,
		RemoteSHA256: hashBytes([]byte("old-remote")),
		RemoteETag:   "old-remote",
	}); err != nil {
		t.Fatalf("save state: %v", err)
	}

	provider := &fakeProvider{remote: pvmsync.RemoteInfo{ETag: "new-remote"}}
	provider.data = []byte("new-remote")
	err = runSyncPush(context.Background(), syncRuntime{
		vaultPath:  vaultPath,
		statePath:  statePath,
		remotePath: "/pwm/pwm.dat",
		provider:   provider,
		out:        &bytes.Buffer{},
	})
	if err == nil || !strings.Contains(err.Error(), "remote vault changed") {
		t.Fatalf("expected remote changed error, got %v", err)
	}
	if len(provider.uploaded) != 0 {
		t.Fatalf("push should not upload on remote change")
	}
}

func TestRunSyncPullAllowsMissingLocalVault(t *testing.T) {
	dir := t.TempDir()
	vaultPath := filepath.Join(dir, "pwm.dat")
	statePath := filepath.Join(dir, "sync-state.json")

	provider := &fakeProvider{remote: pvmsync.RemoteInfo{ETag: "remote"}, data: []byte("remote-vault")}
	err := runSyncPull(context.Background(), syncRuntime{
		vaultPath:  vaultPath,
		statePath:  statePath,
		remotePath: "/pwm/pwm.dat",
		provider:   provider,
		out:        &bytes.Buffer{},
	})
	if err != nil {
		t.Fatalf("runSyncPull() error = %v", err)
	}
	data, err := os.ReadFile(vaultPath)
	if err != nil {
		t.Fatalf("read vault: %v", err)
	}
	if string(data) != "remote-vault" {
		t.Fatalf("vault data = %q", data)
	}
}

func TestRunSyncPullDownloadsVaultAndBacksUpLocalFile(t *testing.T) {
	dir := t.TempDir()
	vaultPath := filepath.Join(dir, "pwm.dat")
	statePath := filepath.Join(dir, "sync-state.json")
	if err := os.WriteFile(vaultPath, []byte("old-local"), 0600); err != nil {
		t.Fatalf("write vault: %v", err)
	}
	oldSHA, err := pvmsync.FileSHA256(vaultPath)
	if err != nil {
		t.Fatalf("hash old vault: %v", err)
	}
	if err := pvmsync.SaveState(statePath, pvmsync.SyncState{
		LocalSHA256:  oldSHA,
		RemoteSHA256: hashBytes([]byte("old-remote")),
		RemoteETag:   "old-remote",
	}); err != nil {
		t.Fatalf("save state: %v", err)
	}

	var out bytes.Buffer
	provider := &fakeProvider{remote: pvmsync.RemoteInfo{ETag: "new-remote"}, data: []byte("remote-vault")}
	err = runSyncPull(context.Background(), syncRuntime{
		vaultPath:  vaultPath,
		statePath:  statePath,
		remotePath: "/pwm/pwm.dat",
		provider:   provider,
		out:        &out,
	})
	if err != nil {
		t.Fatalf("runSyncPull() error = %v", err)
	}
	data, err := os.ReadFile(vaultPath)
	if err != nil {
		t.Fatalf("read vault: %v", err)
	}
	if string(data) != "remote-vault" {
		t.Fatalf("vault data = %q", data)
	}
	backup, err := os.ReadFile(vaultPath + ".bak")
	if err != nil {
		t.Fatalf("read backup: %v", err)
	}
	if string(backup) != "old-local" {
		t.Fatalf("backup = %q", backup)
	}
	if !strings.Contains(out.String(), "pulled") {
		t.Fatalf("output = %q", out.String())
	}
}

func TestRunSyncAutoPushesLocalChange(t *testing.T) {
	dir := t.TempDir()
	vaultPath := filepath.Join(dir, "pwm.dat")
	statePath := filepath.Join(dir, "sync-state.json")
	if err := os.WriteFile(vaultPath, []byte("new-local"), 0600); err != nil {
		t.Fatalf("write vault: %v", err)
	}
	if err := pvmsync.SaveState(statePath, pvmsync.SyncState{
		LocalSHA256:  "old-local",
		RemoteSHA256: hashBytes([]byte("old-remote")),
		RemoteETag:   "same-remote",
	}); err != nil {
		t.Fatalf("save state: %v", err)
	}

	var out bytes.Buffer
	provider := &fakeProvider{remote: pvmsync.RemoteInfo{ETag: "same-remote"}, data: []byte("old-remote")}
	err := runSync(context.Background(), syncRuntime{
		vaultPath:  vaultPath,
		statePath:  statePath,
		remotePath: "/pwm/pwm.dat",
		provider:   provider,
		out:        &out,
	})
	if err != nil {
		t.Fatalf("runSync() error = %v", err)
	}
	if string(provider.uploaded) != "new-local" {
		t.Fatalf("uploaded = %q", provider.uploaded)
	}
}

func TestRunSyncAutoPullsRemoteChange(t *testing.T) {
	dir := t.TempDir()
	vaultPath := filepath.Join(dir, "pwm.dat")
	statePath := filepath.Join(dir, "sync-state.json")
	if err := os.WriteFile(vaultPath, []byte("same-local"), 0600); err != nil {
		t.Fatalf("write vault: %v", err)
	}
	localSHA, err := pvmsync.FileSHA256(vaultPath)
	if err != nil {
		t.Fatalf("hash vault: %v", err)
	}
	if err := pvmsync.SaveState(statePath, pvmsync.SyncState{
		LocalSHA256:  localSHA,
		RemoteSHA256: hashBytes([]byte("old-remote")),
		RemoteETag:   "old-remote",
	}); err != nil {
		t.Fatalf("save state: %v", err)
	}

	provider := &fakeProvider{remote: pvmsync.RemoteInfo{ETag: "new-remote"}, data: []byte("new-remote-data")}
	err = runSync(context.Background(), syncRuntime{
		vaultPath:  vaultPath,
		statePath:  statePath,
		remotePath: "/pwm/pwm.dat",
		provider:   provider,
		out:        &bytes.Buffer{},
	})
	if err != nil {
		t.Fatalf("runSync() error = %v", err)
	}
	data, err := os.ReadFile(vaultPath)
	if err != nil {
		t.Fatalf("read vault: %v", err)
	}
	if string(data) != "new-remote-data" {
		t.Fatalf("vault data = %q", data)
	}
}

func TestRunSyncRefusesFirstSyncWhenBothSidesExist(t *testing.T) {
	dir := t.TempDir()
	vaultPath := filepath.Join(dir, "pwm.dat")
	if err := os.WriteFile(vaultPath, []byte("local"), 0600); err != nil {
		t.Fatalf("write vault: %v", err)
	}

	provider := &fakeProvider{remote: pvmsync.RemoteInfo{ETag: "remote"}, data: []byte("remote")}
	err := runSync(context.Background(), syncRuntime{
		vaultPath:  vaultPath,
		statePath:  filepath.Join(dir, "sync-state.json"),
		remotePath: "/pwm/pwm.dat",
		provider:   provider,
		out:        &bytes.Buffer{},
	})
	if err == nil || !strings.Contains(err.Error(), "first sync") {
		t.Fatalf("expected first sync error, got %v", err)
	}
}

type fakeProvider struct {
	remote   pvmsync.RemoteInfo
	data     []byte
	uploaded []byte
}

func (p *fakeProvider) Stat(context.Context, string) (pvmsync.RemoteInfo, error) {
	return p.remote, nil
}

func (p *fakeProvider) Download(context.Context, string) ([]byte, pvmsync.RemoteInfo, error) {
	return p.data, p.remote, nil
}

func (p *fakeProvider) Upload(_ context.Context, _ string, data []byte) (pvmsync.RemoteInfo, error) {
	p.uploaded = append([]byte(nil), data...)
	return p.remote, nil
}

func hashBytes(data []byte) string {
	return pvmsync.BytesSHA256(data)
}
