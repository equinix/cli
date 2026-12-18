# equinix docs

Generate markdown documentation for this CLI

Generates the command reference as Markdown in the specified directory, in folders that follow the command tree.

Each resource (such as "equinix fabric ports") gets one page with a section for each of its commands. index.md is the root command's page.

```
equinix docs <destination>
```

## Examples

```
  # Generate documentation in the ./docs directory:
  equinix docs ./docs
```

## Options

```
  -h, --help[=true|false]   help for docs
```

## Global options

```
      --config string   config file (default is $HOME/.config/equinix/equinix.yaml)
```
