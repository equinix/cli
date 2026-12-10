## equinix smartview power-events delete-alert-configuration

Delete a power alert configuration

### Synopsis

Permanently deletes a power alert configuration identified by its `alertConfigurationUid`. Deleted configurations cannot be recovered. Consider pausing a configuration instead if you want to temporarily stop alerts without losing the configuration.

Use --request flag to provide optional JSON payload fields.

```
equinix smartview power-events delete-alert-configuration [flags]
```

### Options

```
      --alert-configuration-uid string   Unique identifier (UUID) of the power alert configuration to delete (required)
  -h, --help[=true|false]                help for delete-alert-configuration
      --request string                   JSON payload for request body fields
```

### Options inherited from parent commands

```
      --config string        config file (default is $HOME/.config/equinix/equinix.yaml)
      --debug[=true|false]   Enable debug logging for HTTP requests
  -f, --format string        Format to use for output (json or yaml) (default "json")
```

### SEE ALSO

* [equinix smartview power-events](equinix_smartview_power-events.md)	 - Manage power-events resources

