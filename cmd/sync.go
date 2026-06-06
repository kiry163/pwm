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
	remote, err := runtime.provider.Stat(ctx, runtime.remotePath)
	if err != nil {
		return err
	}
	status := pvmsync.ClassifyStatus(state, localSHA, remote)
	_, err = fmt.Fprintf(runtime.out, "sync status: %s\n", status)
	return err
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
	remoteInfo, err := runtime.provider.Stat(ctx, runtime.remotePath)
	if err != nil {
		return err
	}
	status := pvmsync.ClassifyStatus(state, localSHA, remoteInfo)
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
	if err := pvmsync.SaveState(runtime.statePath, pvmsync.NewState(localSHA, remote)); err != nil {
		return err
	}
	_, err = fmt.Fprintf(runtime.out, "pushed %s\n", runtime.remotePath)
	return err
}

func runSyncPull(ctx context.Context, runtime syncRuntime) error {
	localSHA, err := localVaultSHA(runtime.vaultPath)
	if err != nil {
		return err
	}
	state, err := pvmsync.LoadState(runtime.statePath)
	if err != nil {
		return err
	}
	remoteInfo, err := runtime.provider.Stat(ctx, runtime.remotePath)
	if err != nil {
		return err
	}
	status := pvmsync.ClassifyStatus(state, localSHA, remoteInfo)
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
	if err := pvmsync.SaveState(runtime.statePath, pvmsync.NewState(localSHA, remoteInfo)); err != nil {
		return err
	}
	_, err = fmt.Fprintf(runtime.out, "pulled %s\n", runtime.remotePath)
	return err
}

func localVaultSHA(path string) (string, error) {
	localSHA, err := pvmsync.FileSHA256(path)
	if err != nil {
		if os.IsNotExist(err) {
			return "", nil
		}
		return "", err
	}
	return localSHA, nil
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
