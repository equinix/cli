## equinix fabric route-filter-rules get-route-filter-rule-changes

Get Route Filter Rule Changes

### Synopsis

This API provides capability to retrieve all of a Route Filter Rule's Changes

Use --request flag to provide optional JSON payload fields.

```
equinix fabric route-filter-rules get-route-filter-rule-changes [flags]
```

### Options

```
  -h, --help[=true|false]             help for get-route-filter-rule-changes
      --limit int                     limit field
      --offset int                    offset field
      --request string                JSON payload for additional optional fields not exposed as flags
      --route-filter-id string        Route Filters Id (required)
      --route-filter-rule-id string   Route  Filter  Rules Id (required)
```

### Options inherited from parent commands

```
      --config string        config file (default is $HOME/.config/equinix/equinix.yaml)
      --debug[=true|false]   Enable debug logging for HTTP requests
  -f, --format string        Format to use for output (json or yaml) (default "json")
```

### SEE ALSO

* [equinix fabric route-filter-rules](equinix_fabric_route-filter-rules.md)	 - Manage route-filter-rules resources

