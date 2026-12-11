## equinix smartview power-events search-alert-configurations

Search power alert configurations

### Synopsis

Returns a paginated list of power alert configurations matching the specified filters. Results can be filtered by IBX and state. Both `limit` and `offset` are required to control pagination.

Use --request flag to provide optional JSON payload fields.

```
equinix smartview power-events search-alert-configurations [flags]
```

### Options

```
  -h, --help[=true|false]   help for search-alert-configurations
      --ibx string          ibx field (JSON or string)
      --limit int           limit field
      --offset int          offset field
      --request string      JSON payload for additional optional fields not exposed as flags
      --state string        state field (JSON or string)
```

### Options inherited from parent commands

```
      --config string        config file (default is $HOME/.config/equinix/equinix.yaml)
      --debug[=true|false]   Enable debug logging for HTTP requests
  -f, --format string        Format to use for output (json or yaml) (default "json")
```

### SEE ALSO

* [equinix smartview power-events](equinix_smartview_power-events.md)	 - Manage power-events resources

