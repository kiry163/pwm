package sync

import (
	"os"
	"path/filepath"
	"testing"
)

func TestFileSHA256(t *testing.T) {
	path := filepath.Join(t.TempDir(), "pwm.dat")
	if err := os.WriteFile(path, []byte("vault-data"), 0600); err != nil {
		t.Fatalf("write vault: %v", err)
	}

	got, err := FileSHA256(path)
	if err != nil {
		t.Fatalf("FileSHA256() error = %v", err)
	}
	want := "d427bc41c9e1b2417f4a61d466e647bee40d1ac9b68943b82052b5aaff902567"
	if got != want {
		t.Fatalf("hash = %q, want %q", got, want)
	}
}

func TestSyncStateRoundTrip(t *testing.T) {
	path := filepath.Join(t.TempDir(), "sync-state.json")
	state := SyncState{
		LocalSHA256:  "local",
		RemoteSHA256: "remote",
		RemoteETag:   "etag",
	}

	if err := SaveState(path, state); err != nil {
		t.Fatalf("SaveState() error = %v", err)
	}
	loaded, err := LoadState(path)
	if err != nil {
		t.Fatalf("LoadState() error = %v", err)
	}
	if loaded.LocalSHA256 != "local" || loaded.RemoteSHA256 != "remote" || loaded.RemoteETag != "etag" {
		t.Fatalf("loaded state = %#v", loaded)
	}
}

func TestClassifyStatusDetectsConflict(t *testing.T) {
	status := ClassifyStatus(SyncState{
		LocalSHA256:  "old-local",
		RemoteSHA256: "old-remote",
	}, "new-local", "new-remote")

	if status != StatusConflict {
		t.Fatalf("status = %s, want %s", status, StatusConflict)
	}
}

func TestClassifyStatusDetectsLocalOnlyChange(t *testing.T) {
	status := ClassifyStatus(SyncState{
		LocalSHA256:  "old-local",
		RemoteSHA256: "same-remote",
	}, "new-local", "same-remote")

	if status != StatusLocalChanged {
		t.Fatalf("status = %s, want %s", status, StatusLocalChanged)
	}
}

func TestClassifyStatusDetectsRemoteOnlyChange(t *testing.T) {
	status := ClassifyStatus(SyncState{
		LocalSHA256:  "same-local",
		RemoteSHA256: "old-remote",
	}, "same-local", "new-remote")

	if status != StatusRemoteChanged {
		t.Fatalf("status = %s, want %s", status, StatusRemoteChanged)
	}
}

func TestClassifyStatusIgnoresRemoteMetadataChangesWhenHashMatches(t *testing.T) {
	status := ClassifyStatus(SyncState{
		LocalSHA256:  "same-local",
		RemoteSHA256: "same-remote",
		RemoteETag:   "old-etag",
	}, "same-local", "same-remote")

	if status != StatusInSync {
		t.Fatalf("status = %s, want %s", status, StatusInSync)
	}
}
