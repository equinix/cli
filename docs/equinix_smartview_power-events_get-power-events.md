## equinix smartview power-events get-power-events

Search power events

### Synopsis

This endpoint returns all power events in a paginated way. Allows narrowing returned results by submitting additional query filters. Results can be filtered by IBX, status, and collection date. Both `limit` and `offset` are required to control pagination.

Use --request flag to provide optional JSON payload fields.

```
equinix smartview power-events get-power-events [flags]
```

### Options

```
      --edge-collected-on string   edge-collected-on field
  -h, --help[=true|false]          help for get-power-events
      --ibx string                 ibx field (JSON or string)
      --limit int                  limit field
      --offset int                 offset field
      --request string             JSON payload for additional optional fields not exposed as flags
      --status string              status field (JSON or string)
```

### Options inherited from parent commands

```
      --config string        config file (default is $HOME/.config/equinix/equinix.yaml)
      --debug[=true|false]   Enable debug logging for HTTP requests
  -f, --format string        Format to use for output (json or yaml) (default "json")
```

### SEE ALSO

* [equinix smartview power-events](equinix_smartview_power-events.md)	 - Manage power-events resources

