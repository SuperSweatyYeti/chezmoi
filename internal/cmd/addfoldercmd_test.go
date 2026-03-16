package cmd

import (
	"strings"
	"testing"

	"github.com/alecthomas/assert/v2"
	vfs "github.com/twpayne/go-vfs/v5"
	"github.com/twpayne/go-vfs/v5/vfst"

	"chezmoi.io/chezmoi/internal/chezmoitest"
)

func TestAddFolderCmdRejectsNonExistentPath(t *testing.T) {
	chezmoitest.WithTestFS(t, map[string]any{
		"/home/user/.local/share/chezmoi": &vfst.Dir{Perm: 0o755},
	}, func(fileSystem vfs.FS) {
		err := newTestConfig(t, fileSystem).execute([]string{"add-folder", "~/.config/doesnotexist"})
		assert.Error(t, err)
	})
}

func TestAddFolderCmdRejectsFile(t *testing.T) {
	chezmoitest.WithTestFS(t, map[string]any{
		"/home/user/.local/share/chezmoi": &vfst.Dir{Perm: 0o755},
		"/home/user/.bashrc":              "# contents\n",
	}, func(fileSystem vfs.FS) {
		err := newTestConfig(t, fileSystem).execute([]string{"add-folder", "~/.bashrc"})
		assert.Error(t, err)
	})
}

func TestAddFolderCmdNoDuplicates(t *testing.T) {
	chezmoitest.WithTestFS(t, map[string]any{
		"/home/user/.local/share/chezmoi": &vfst.Dir{Perm: 0o755},
		"/home/user/.config/myapp":        &vfst.Dir{Perm: 0o755},
	}, func(fileSystem vfs.FS) {
		// First registration should succeed.
		assert.NoError(t, newTestConfig(t, fileSystem).execute([]string{"add-folder", "~/.config/myapp"}))
		// Second registration should also succeed (silently ignored).
		assert.NoError(t, newTestConfig(t, fileSystem).execute([]string{"add-folder", "~/.config/myapp"}))
	})
}

func TestStatusCmdShowsWatchedFolderUnmanaged(t *testing.T) {
	chezmoitest.WithTestFS(t, map[string]any{
		"/home/user/.local/share/chezmoi": &vfst.Dir{Perm: 0o755},
		"/home/user/.config/myapp":        &vfst.Dir{Perm: 0o755},
		"/home/user/.config/myapp/config": "# app config\n",
	}, func(fileSystem vfs.FS) {
		// Register the watched folder.
		assert.NoError(t, newTestConfig(t, fileSystem).execute([]string{"add-folder", "~/.config/myapp"}))

		// Status should report the unmanaged file.
		stdout := strings.Builder{}
		assert.NoError(t, newTestConfig(t, fileSystem, withStdout(&stdout)).execute([]string{"status"}))
		assert.Equal(t, chezmoitest.JoinLines("?? .config/myapp/config"), stdout.String())
	})
}

func TestStatusCmdIgnoresWatchedFolderManagedFiles(t *testing.T) {
	chezmoitest.WithTestFS(t, map[string]any{
		"/home/user/.local/share/chezmoi": map[string]any{
			"dot_config/myapp/config": "# app config\n",
		},
		"/home/user/.config/myapp":        &vfst.Dir{Perm: 0o755},
		"/home/user/.config/myapp/config": "# app config\n",
	}, func(fileSystem vfs.FS) {
		// Register the watched folder.
		assert.NoError(t, newTestConfig(t, fileSystem).execute([]string{"add-folder", "~/.config/myapp"}))

		// Status should NOT report the file since it's already managed.
		stdout := strings.Builder{}
		assert.NoError(t, newTestConfig(t, fileSystem, withStdout(&stdout)).execute([]string{"status"}))
		// The managed file should not show as unmanaged.
		assert.NotContains(t, stdout.String(), "??")
	})
}

func TestReAddFolderCmdAddsUnmanagedFiles(t *testing.T) {
	chezmoitest.WithTestFS(t, map[string]any{
		"/home/user/.local/share/chezmoi": &vfst.Dir{Perm: 0o755},
		"/home/user/.config/myapp":        &vfst.Dir{Perm: 0o755},
		"/home/user/.config/myapp/config": "# app config\n",
	}, func(fileSystem vfs.FS) {
		// Register the watched folder.
		assert.NoError(t, newTestConfig(t, fileSystem).execute([]string{"add-folder", "~/.config/myapp"}))

		// Re-add-folder should add the unmanaged file to source state.
		assert.NoError(t, newTestConfig(t, fileSystem).execute([]string{"re-add-folder"}))

		// Verify the file was added to the source state.
		vfst.RunTests(t, fileSystem, "",
			vfst.TestPath("/home/user/.local/share/chezmoi/dot_config/myapp/config",
				vfst.TestModeIsRegular(),
				vfst.TestContentsString("# app config\n"),
			),
		)

		// Status should no longer report the file as unmanaged.
		stdout := strings.Builder{}
		assert.NoError(t, newTestConfig(t, fileSystem, withStdout(&stdout)).execute([]string{"status"}))
		assert.NotContains(t, stdout.String(), "??")
	})
}

func TestStatusCmdNoWatchedFolders(t *testing.T) {
	chezmoitest.WithTestFS(t, map[string]any{
		"/home/user/.local/share/chezmoi": &vfst.Dir{Perm: 0o755},
		"/home/user/.config/myapp":        &vfst.Dir{Perm: 0o755},
		"/home/user/.config/myapp/config": "# app config\n",
	}, func(fileSystem vfs.FS) {
		// Without adding a watched folder, status should NOT report the file.
		stdout := strings.Builder{}
		assert.NoError(t, newTestConfig(t, fileSystem, withStdout(&stdout)).execute([]string{"status"}))
		assert.NotContains(t, stdout.String(), "??")
	})
}

func TestStatusCmdRespectsIgnoreRules(t *testing.T) {
	chezmoitest.WithTestFS(t, map[string]any{
		"/home/user/.local/share/chezmoi": map[string]any{
			".chezmoiignore": ".config/myapp/cache\n",
		},
		"/home/user/.config/myapp":              &vfst.Dir{Perm: 0o755},
		"/home/user/.config/myapp/config":       "# app config\n",
		"/home/user/.config/myapp/cache":        "cached data\n",
	}, func(fileSystem vfs.FS) {
		// Register the watched folder.
		assert.NoError(t, newTestConfig(t, fileSystem).execute([]string{"add-folder", "~/.config/myapp"}))

		// Status should report config but not cache (which is ignored).
		stdout := strings.Builder{}
		assert.NoError(t, newTestConfig(t, fileSystem, withStdout(&stdout)).execute([]string{"status"}))
		assert.Contains(t, stdout.String(), ".config/myapp/config")
		assert.NotContains(t, stdout.String(), ".config/myapp/cache")
	})
}
