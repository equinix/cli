## equinix smartview power-events pause-alert-configuration

Pause a power alert configuration

### Synopsis

Pauses an active power alert configuration. When paused, the configuration will not trigger any new power event alerts until it is resumed. The configuration remains accessible and can be resumed at any time.

Use --request flag to provide optional JSON payload fields.

```
equinix smartview power-events pause-alert-configuration [flags]
```

### Options

```
      --alert-configuration-uid string   Unique identifier (UUID) of the power alert configuration to pause (required)
  -h, --help[=true|false]                help for pause-alert-configuration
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

