## equinix fabric metrics get-metric-by-asset-id

Get Metrics by Asset Id (Deprecated)

### Synopsis

This API provides capability to retrieve Metrics of an asset id Deprecated

Use --request flag to provide optional JSON payload fields.

```
equinix fabric metrics get-metric-by-asset-id [flags]
```

### Options

```
      --asset string        asset (required)
      --asset-id string     asset UUID (required)
  -h, --help[=true|false]   help for get-metric-by-asset-id
      --limit int           limit field
      --name string         name field
      --offset int          offset field
      --request string      JSON payload for additional optional fields not exposed as flags
```

### Options inherited from parent commands

```
      --config string        config file (default is $HOME/.config/equinix/equinix.yaml)
      --debug[=true|false]   Enable debug logging for HTTP requests
  -f, --format string        Format to use for output (json or yaml) (default "json")
```

### SEE ALSO

* [equinix fabric metrics](equinix_fabric_metrics.md)	 - Manage metrics resources

