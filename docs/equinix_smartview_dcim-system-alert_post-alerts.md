## equinix smartview dcim-system-alert post-alerts

System alerts search

### Synopsis

This endpoint returns all system alerts in a paginated way allows narrowing returned results by submitting additional search filters. Allowed search filters.

Use --request flag to provide optional JSON payload fields.

```
equinix smartview dcim-system-alert post-alerts [flags]
```

### Options

```
      --asset-classification string   asset-classification field
      --edge-collected-on string      edge-collected-on field
  -h, --help[=true|false]             help for post-alerts
      --limit int                     limit field
      --offset int                    offset field
      --request string                JSON payload for additional optional fields not exposed as flags
      --status string                 status field
```

### Options inherited from parent commands

```
      --config string        config file (default is $HOME/.config/equinix/equinix.yaml)
      --debug[=true|false]   Enable debug logging for HTTP requests
  -f, --format string        Format to use for output (json or yaml) (default "json")
```

### SEE ALSO

* [equinix smartview dcim-system-alert](equinix_smartview_dcim-system-alert.md)	 - Manage dcim-system-alert resources

