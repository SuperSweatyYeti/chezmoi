# `add-folder` *destDir*

Register *destDir* as a watched folder. `chezmoi status` and `chezmoi diff`
will report any files under *destDir* that are not yet in the source state,
using the `??` prefix. Use `chezmoi re-add-folder` to add those files to the
source state.

The path is expanded (`~` is replaced with the home directory) and resolved to
an absolute path. The path must exist and be a directory. Duplicate
registrations are silently ignored.

## Examples

```sh
chezmoi add-folder ~/.config/myapp
chezmoi add-folder ~/.ssh
```
