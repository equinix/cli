## equinix fabric route-aggregation-rules get-route-aggregation-rule-changes

Get Route Aggregation Rule Changes

### Synopsis

This API provides capability to retrieve all of a Route Aggregation Rule's Changes

Use --request flag to provide optional JSON payload fields.

```
equinix fabric route-aggregation-rules get-route-aggregation-rule-changes [flags]
```

### Options

```
  -h, --help[=true|false]                  help for get-route-aggregation-rule-changes
      --limit int                          limit field
      --offset int                         offset field
      --request string                     JSON payload for additional optional fields not exposed as flags
      --route-aggregation-id string        Route Aggregations Id (required)
      --route-aggregation-rule-id string   Route Aggregation Rules Id (required)
```

### Options inherited from parent commands

```
      --config string        config file (default is $HOME/.config/equinix/equinix.yaml)
      --debug[=true|false]   Enable debug logging for HTTP requests
  -f, --format string        Format to use for output (json or yaml) (default "json")
```

### SEE ALSO

* [equinix fabric route-aggregation-rules](equinix_fabric_route-aggregation-rules.md)	 - Manage route-aggregation-rules resources

