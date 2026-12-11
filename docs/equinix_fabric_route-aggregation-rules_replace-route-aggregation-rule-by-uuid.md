## equinix fabric route-aggregation-rules replace-route-aggregation-rule-by-uuid

Replace Route Aggregation Rule

### Synopsis

This API provides capability to replace a Route Aggregation Rule completely

Use --request flag to provide optional JSON payload fields.

```
equinix fabric route-aggregation-rules replace-route-aggregation-rule-by-uuid [flags]
```

### Options

```
  -h, --help[=true|false]                                           help for replace-route-aggregation-rule-by-uuid
      --request string                                              JSON payload for additional optional fields not exposed as flags
      --route-aggregation-id string                                 Route Aggregations Id (required)
      --route-aggregation-rule-id string                            Route Aggregation Rules Id (required)
      --route-aggregation-rules-base-additional-properties string   route-aggregation-rules-base-additional-properties (JSON)
      --route-aggregation-rules-base-description string             Customer-provided Route Aggregation Rule description
      --route-aggregation-rules-base-name string                    route-aggregation-rules-base-name
      --route-aggregation-rules-base-prefix string                  route-aggregation-rules-base-prefix
```

### Options inherited from parent commands

```
      --config string        config file (default is $HOME/.config/equinix/equinix.yaml)
      --debug[=true|false]   Enable debug logging for HTTP requests
  -f, --format string        Format to use for output (json or yaml) (default "json")
```

### SEE ALSO

* [equinix fabric route-aggregation-rules](equinix_fabric_route-aggregation-rules.md)	 - Manage route-aggregation-rules resources

