## equinix fabric route-aggregation-rules patch-route-aggregation-rule-by-uuid

Update Route Aggregation Rule

### Synopsis

This API provides capability to partially update a Route Aggregation Rule

Use --request flag to provide optional JSON payload fields.

```
equinix fabric route-aggregation-rules patch-route-aggregation-rule-by-uuid [flags]
```

### Options

```
  -h, --help[=true|false]                                   help for patch-route-aggregation-rule-by-uuid
      --request string                                      JSON payload for additional optional fields not exposed as flags
      --route-aggregation-id string                         Route Aggregations Id (required)
      --route-aggregation-rule-id string                    Route Aggregation Rules Id (required)
      --route-aggregation-rules-patch-request-item string   route-aggregation-rules-patch-request-item field (JSON or string)
```

### Options inherited from parent commands

```
      --config string        config file (default is $HOME/.config/equinix/equinix.yaml)
      --debug[=true|false]   Enable debug logging for HTTP requests
  -f, --format string        Format to use for output (json or yaml) (default "json")
```

### SEE ALSO

* [equinix fabric route-aggregation-rules](equinix_fabric_route-aggregation-rules.md)	 - Manage route-aggregation-rules resources

