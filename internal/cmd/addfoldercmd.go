package cmd

import (
	"fmt"

	"github.com/spf13/cobra"

	"chezmoi.io/chezmoi/internal/chezmoi"
)

type addFolderCmdConfig struct{}

func (c *Config) newAddFolderCmd() *cobra.Command {
	addFolderCmd := &cobra.Command{
		GroupID: groupIDDaily,
		Use:     "add-folder destDir",
		Short:   "Register a destination directory for folder tracking",
		Long:    mustLongHelp("add-folder"),
		Example: example("add-folder"),
		Args:    cobra.ExactArgs(1),
		RunE:    c.runAddFolderCmd,
		Annotations: newAnnotations(
			persistentStateModeReadWrite,
		),
	}

	return addFolderCmd
}

func (c *Config) runAddFolderCmd(cmd *cobra.Command, args []string) error {
	destDirAbsPath, err := chezmoi.NewAbsPathFromExtPath(args[0], c.homeDirAbsPath)
	if err != nil {
		return err
	}

	// Validate that the path exists and is a directory.
	fileInfo, err := c.destSystem.Stat(destDirAbsPath)
	if err != nil {
		return err
	}
	if !fileInfo.IsDir() {
		return fmt.Errorf("%s: not a directory", destDirAbsPath)
	}

	// Check if already registered to avoid duplicates.
	key := []byte(destDirAbsPath.String())
	existing, err := c.persistentState.Get(chezmoi.WatchedFoldersBucket, key)
	if err != nil {
		return err
	}
	if existing != nil {
		// Already registered; nothing to do.
		return nil
	}

	// Store the watched folder path in persistent state.
	return c.persistentState.Set(chezmoi.WatchedFoldersBucket, key, []byte("{}"))
}
