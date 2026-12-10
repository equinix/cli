## equinix fabric route-aggregations get-route-aggregation-changes

Get Route Aggregation Changes

### Synopsis

This API provides capability to retrieve all of a Route Aggregation's Changes

Use --request flag to provide optional JSON payload fields.

```
equinix fabric route-aggregations get-route-aggregation-changes [flags]
```

### Options

```
  -h, --help[=true|false]             help for get-route-aggregation-changes
      --limit int                     limit field
      --offset int                    offset field
      --request string                JSON payload for additional optional fields not exposed as flags
      --route-aggregation-id string   Route Aggregations Id (required)
```

### Options inherited from parent commands

```
      --config string        config file (default is $HOME/.config/equinix/equinix.yaml)
      --debug[=true|false]   Enable debug logging for HTTP requests
  -f, --format string        Format to use for output (json or yaml) (default "json")
```

### SEE ALSO

* [equinix fabric route-aggregations](equinix_fabric_route-aggregations.md)	 - Manage route-aggregations resources

