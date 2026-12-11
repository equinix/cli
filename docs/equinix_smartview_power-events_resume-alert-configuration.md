## equinix smartview power-events resume-alert-configuration

Resume a power alert configuration

### Synopsis

Resumes a previously paused power alert configuration, returning it to ACTIVE state. Once resumed, the configuration will begin triggering alerts again when its defined conditions are met.

Use --request flag to provide optional JSON payload fields.

```
equinix smartview power-events resume-alert-configuration [flags]
```

### Options

```
      --alert-configuration-uid string   Unique identifier (UUID) of the power alert configuration to resume (required)
  -h, --help[=true|false]                help for resume-alert-configuration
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

