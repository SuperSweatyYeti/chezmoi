package cmd

import (
	"io/fs"

	"github.com/spf13/cobra"

	"chezmoi.io/chezmoi/internal/chezmoi"
)

type reAddFolderCmdConfig struct{}

func (c *Config) newReAddFolderCmd() *cobra.Command {
	reAddFolderCmd := &cobra.Command{
		GroupID: groupIDDaily,
		Use:     "re-add-folder",
		Short:   "Add unmanaged files under watched folders to the source state",
		Long:    mustLongHelp("re-add-folder"),
		Example: example("re-add-folder"),
		Args:    cobra.NoArgs,
		RunE:    c.makeRunEWithSourceState(c.runReAddFolderCmd),
		Annotations: newAnnotations(
			modifiesSourceDirectory,
			persistentStateModeReadWrite,
			requiresSourceDirectory,
		),
	}

	return reAddFolderCmd
}

func (c *Config) runReAddFolderCmd(cmd *cobra.Command, args []string, sourceState *chezmoi.SourceState) error {
	unmanaged, err := c.unmanagedInWatchedFolders(sourceState)
	if err != nil {
		return err
	}

	if len(unmanaged) == 0 {
		return nil
	}

	destAbsPathInfos := make(map[chezmoi.AbsPath]fs.FileInfo)
	for _, absPath := range unmanaged {
		fileInfo, err := c.destSystem.Lstat(absPath)
		if err != nil {
			return err
		}
		if err := sourceState.AddDestAbsPathInfos(destAbsPathInfos, c.destSystem, absPath, fileInfo); err != nil {
			return err
		}
	}

	return sourceState.Add(c.sourceSystem, c.persistentState, c.destSystem, destAbsPathInfos, &chezmoi.AddOptions{
		Filter:     chezmoi.NewEntryTypeFilter(chezmoi.EntryTypesAll, chezmoi.EntryTypesNone),
		PreAddFunc: c.defaultPreAddFunc,
		Errorf:     c.errorf,
	})
}
