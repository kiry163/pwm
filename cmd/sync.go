package cmd

import (
	"context"
	"fmt"
	"io"
	"os"

	"github.com/kiry163/pwm/internal/config"
	pvmsync "github.com/kiry163/pwm/internal/sync"
	"github.com/spf13/cobra"
)

type syncRuntime struct {
	vaultPath  string
	statePath  string
	remotePath string
	provider   pvmsync.Provider
	out        io.Writer
}

var syncCmd = &cobra.Command{
	Use:   "sync",
	Short: "Sync encrypted vault through WebDAV",
	Run: func(cmd *cobra.Command, args []string) {
		runtime, err := newSyncRuntime()
		if err != nil {
			fmt.Println("Error preparing sync:", err)
			return
		}
		if err := runSync(cmd.Context(), runtime); err != nil {
			fmt.Println("Error syncing vault:", err)
		}
	},
}

var syncStatusCmd = &cobra.Command{
	Use:   "status",
	Short: "Show vault sync status",
	Run: func(cmd *cobra.Command, args []string) {
		runtime, err := newSyncRuntime()
		if err != nil {
			fmt.Println("Error preparing sync:", err)
			return
		}
		if err := runSyncStatus(cmd.Context(), runtime); err != nil {
			fmt.Println("Error checking sync status:", err)
		}
	},
}

var syncPullCmd = &cobra.Command{
	Use:   "pull",
	Short: "Download encrypted vault from WebDAV",
	Run: func(cmd *cobra.Command, args []string) {
		runtime, err := newSyncRuntime()
		if err != nil {
			fmt.Println("Error preparing sync:", err)
			return
		}
		if err := runSyncPull(cmd.Context(), runtime); err != nil {
			fmt.Println("Error pulling vault:", err)
		}
	},
}

var syncPushCmd = &cobra.Command{
	Use:   "push",
	Short: "Upload encrypted vault to WebDAV",
	Run: func(cmd *cobra.Command, args []string) {
		runtime, err := newSyncRuntime()
		if err != nil {
			fmt.Println("Error preparing sync:", err)
			return
		}
		if err := runSyncPush(cmd.Context(), runtime); err != nil {
			fmt.Println("Error pushing vault:", err)
		}
	},
}

func init() {
	rootCmd.AddCommand(syncCmd)
	syncCmd.AddCommand(syncStatusCmd, syncPullCmd, syncPushCmd)
}

func newSyncRuntime() (syncRuntime, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return syncRuntime{}, err
	}
	cfg, err := config.Load(defaultConfigPath(home))
	if err != nil {
		return syncRuntime{}, err
	}
	return syncRuntime{
		vaultPath:  defaultVaultPath(home),
		statePath:  defaultSyncStatePath(home),
		remotePath: cfg.Sync.RemotePath,
		provider: pvmsync.NewWebDAVProvider(
			cfg.Sync.WebDAV.URL,
			cfg.Sync.WebDAV.Username,
			cfg.Sync.WebDAV.Password,
		),
		out: os.Stdout,
	}, nil
}

func runSyncStatus(ctx context.Context, runtime syncRuntime) error {
	localSHA, err := pvmsync.FileSHA256(runtime.vaultPath)
	if err != nil {
		return err
	}
	state, err := pvmsync.LoadState(runtime.statePath)
	if err != nil {
		return err
	}
	remoteSHA, _, err := remoteVaultSHA(ctx, runtime)
	if err != nil {
		return err
	}
	status := pvmsync.ClassifyStatus(state, localSHA, remoteSHA)
	_, err = fmt.Fprintf(runtime.out, "sync status: %s\n", status)
	return err
}

func runSync(ctx context.Context, runtime syncRuntime) error {
	localSHA, localExists, err := localVaultSHA(runtime.vaultPath)
	if err != nil {
		return err
	}
	state, err := pvmsync.LoadState(runtime.statePath)
	if err != nil {
		return err
	}
	remoteSHA, _, err := remoteVaultSHA(ctx, runtime)
	if err != nil {
		return err
	}

	if state.LocalSHA256 == "" && state.RemoteSHA256 == "" {
		if !localExists {
			return runSyncPull(ctx, runtime)
		}
		return fmt.Errorf("first sync requires explicit direction: run 'pwm sync pull' or 'pwm sync push'")
	}

	status := pvmsync.ClassifyStatus(state, localSHA, remoteSHA)
	switch status {
	case pvmsync.StatusInSync:
		_, err := fmt.Fprintln(runtime.out, "already in sync")
		return err
	case pvmsync.StatusLocalChanged:
		return runSyncPush(ctx, runtime)
	case pvmsync.StatusRemoteChanged:
		return runSyncPull(ctx, runtime)
	case pvmsync.StatusConflict:
		return fmt.Errorf("sync conflict: local and remote vault changed")
	default:
		return fmt.Errorf("unknown sync status %q", status)
	}
}

func runSyncPush(ctx context.Context, runtime syncRuntime) error {
	localSHA, err := pvmsync.FileSHA256(runtime.vaultPath)
	if err != nil {
		return err
	}
	state, err := pvmsync.LoadState(runtime.statePath)
	if err != nil {
		return err
	}
	remoteSHA, _, err := remoteVaultSHA(ctx, runtime)
	if err != nil {
		return err
	}
	status := pvmsync.ClassifyStatus(state, localSHA, remoteSHA)
	if status == pvmsync.StatusRemoteChanged || status == pvmsync.StatusConflict {
		return fmt.Errorf("remote vault changed; run pull before push")
	}

	data, err := os.ReadFile(runtime.vaultPath)
	if err != nil {
		return err
	}
	remote, err := runtime.provider.Upload(ctx, runtime.remotePath, data)
	if err != nil {
		return err
	}
	remoteSHA = pvmsync.BytesSHA256(data)
	if err := pvmsync.SaveState(runtime.statePath, pvmsync.NewState(localSHA, remoteSHA, remote)); err != nil {
		return err
	}
	_, err = fmt.Fprintf(runtime.out, "pushed %s\n", runtime.remotePath)
	return err
}

func runSyncPull(ctx context.Context, runtime syncRuntime) error {
	localSHA, _, err := localVaultSHA(runtime.vaultPath)
	if err != nil {
		return err
	}
	state, err := pvmsync.LoadState(runtime.statePath)
	if err != nil {
		return err
	}
	remoteSHA, remoteInfo, err := remoteVaultSHA(ctx, runtime)
	if err != nil {
		return err
	}
	status := pvmsync.ClassifyStatus(state, localSHA, remoteSHA)
	if status == pvmsync.StatusConflict {
		return fmt.Errorf("sync conflict: local and remote vault changed")
	}

	data, remoteInfo, err := runtime.provider.Download(ctx, runtime.remotePath)
	if err != nil {
		return err
	}
	if err := backupFile(runtime.vaultPath); err != nil {
		return err
	}
	if err := os.WriteFile(runtime.vaultPath, data, 0600); err != nil {
		return err
	}
	localSHA, err = pvmsync.FileSHA256(runtime.vaultPath)
	if err != nil {
		return err
	}
	remoteSHA = pvmsync.BytesSHA256(data)
	if err := pvmsync.SaveState(runtime.statePath, pvmsync.NewState(localSHA, remoteSHA, remoteInfo)); err != nil {
		return err
	}
	_, err = fmt.Fprintf(runtime.out, "pulled %s\n", runtime.remotePath)
	return err
}

func localVaultSHA(path string) (string, bool, error) {
	localSHA, err := pvmsync.FileSHA256(path)
	if err != nil {
		if os.IsNotExist(err) {
			return "", false, nil
		}
		return "", false, err
	}
	return localSHA, true, nil
}

func remoteVaultSHA(ctx context.Context, runtime syncRuntime) (string, pvmsync.RemoteInfo, error) {
	data, info, err := runtime.provider.Download(ctx, runtime.remotePath)
	if err != nil {
		return "", pvmsync.RemoteInfo{}, err
	}
	return pvmsync.BytesSHA256(data), info, nil
}

func backupFile(path string) error {
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}
	return os.WriteFile(path+".bak", data, 0600)
}
