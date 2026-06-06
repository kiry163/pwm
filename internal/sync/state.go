package sync

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"io"
	"os"
	"path/filepath"
)

type Status string

const (
	StatusInSync        Status = "in_sync"
	StatusLocalChanged  Status = "local_changed"
	StatusRemoteChanged Status = "remote_changed"
	StatusConflict      Status = "conflict"
)

type RemoteInfo struct {
	ETag         string
	LastModified string
	Size         int64
}

type SyncState struct {
	LocalSHA256        string `json:"local_sha256"`
	RemoteETag         string `json:"remote_etag"`
	RemoteLastModified string `json:"remote_last_modified"`
}

func FileSHA256(path string) (string, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer f.Close()

	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return "", err
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

func LoadState(path string) (SyncState, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return SyncState{}, nil
		}
		return SyncState{}, err
	}

	var state SyncState
	if err := json.Unmarshal(data, &state); err != nil {
		return SyncState{}, err
	}
	return state, nil
}

func SaveState(path string, state SyncState) error {
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		return err
	}
	data, err := json.MarshalIndent(state, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0600)
}

func ClassifyStatus(previous SyncState, currentLocalSHA string, currentRemote RemoteInfo) Status {
	localChanged := previous.LocalSHA256 != "" && previous.LocalSHA256 != currentLocalSHA
	remoteChanged := previous.remoteVersion() != "" && previous.remoteVersion() != remoteVersion(currentRemote)

	if localChanged && remoteChanged {
		return StatusConflict
	}
	if localChanged {
		return StatusLocalChanged
	}
	if remoteChanged {
		return StatusRemoteChanged
	}
	return StatusInSync
}

func NewState(localSHA string, remote RemoteInfo) SyncState {
	return SyncState{
		LocalSHA256:        localSHA,
		RemoteETag:         remote.ETag,
		RemoteLastModified: remote.LastModified,
	}
}

func (s SyncState) remoteVersion() string {
	if s.RemoteETag != "" {
		return s.RemoteETag
	}
	return s.RemoteLastModified
}

func remoteVersion(info RemoteInfo) string {
	if info.ETag != "" {
		return info.ETag
	}
	return info.LastModified
}
