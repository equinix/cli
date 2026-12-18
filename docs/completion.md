# equinix completion

Generate the autocompletion script for the specified shell

Generate the autocompletion script for equinix for the specified shell.
See each sub-command's help for details on how to use the generated script.

## Global options

```
      --config string   config file (default is $HOME/.config/equinix/equinix.yaml)
```

## Commands

| Command | Description |
| --- | --- |
| [bash](#bash) | Generate the autocompletion script for bash |
| [fish](#fish) | Generate the autocompletion script for fish |
| [powershell](#powershell) | Generate the autocompletion script for powershell |
| [zsh](#zsh) | Generate the autocompletion script for zsh |

## bash

Generate the autocompletion script for bash

Generate the autocompletion script for the bash shell.

This script depends on the 'bash-completion' package.
If it is not installed already, you can install it via your OS's package manager.

To load completions in your current shell session:

	source <(equinix completion bash)

To load completions for every new session, execute once:

#### Linux:

	equinix completion bash > /etc/bash_completion.d/equinix

#### macOS:

	equinix completion bash > $(brew --prefix)/etc/bash_completion.d/equinix

You will need to start a new shell for this setup to take effect.

```
equinix completion bash
```

**Options**

```
      --no-descriptions[=true|false]   disable completion descriptions
```

## fish

Generate the autocompletion script for fish

Generate the autocompletion script for the fish shell.

To load completions in your current shell session:

	equinix completion fish | source

To load completions for every new session, execute once:

	equinix completion fish > ~/.config/fish/completions/equinix.fish

You will need to start a new shell for this setup to take effect.

```
equinix completion fish [flags]
```

**Options**

```
      --no-descriptions[=true|false]   disable completion descriptions
```

## powershell

Generate the autocompletion script for powershell

Generate the autocompletion script for powershell.

To load completions in your current shell session:

	equinix completion powershell | Out-String | Invoke-Expression

To load completions for every new session, add the output of the above command
to your powershell profile.

```
equinix completion powershell [flags]
```

**Options**

```
      --no-descriptions[=true|false]   disable completion descriptions
```

## zsh

Generate the autocompletion script for zsh

Generate the autocompletion script for the zsh shell.

If shell completion is not already enabled in your environment you will need
to enable it.  You can execute the following once:

	echo "autoload -U compinit; compinit" >> ~/.zshrc

To load completions in your current shell session:

	source <(equinix completion zsh)

To load completions for every new session, execute once:

#### Linux:

	equinix completion zsh > "${fpath[1]}/_equinix"

#### macOS:

	equinix completion zsh > $(brew --prefix)/share/zsh/site-functions/_equinix

You will need to start a new shell for this setup to take effect.

```
equinix completion zsh [flags]
```

**Options**

```
      --no-descriptions[=true|false]   disable completion descriptions
```
