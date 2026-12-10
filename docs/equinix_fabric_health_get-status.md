## equinix fabric health get-status

Get Service Status

### Synopsis

Retrieves the operational health status of all Equinix Fabric services, enabling customers to monitor service availability and detect potential disruptions across regions where they have a presence. Supports an optional query parameter to filter results by customer

Use --request flag to provide optional JSON payload fields.

```
equinix fabric health get-status [flags]
```

### Options

```
  -h, --help[=true|false]   help for get-status
      --request string      JSON payload for request body fields
```

### Options inherited from parent commands

```
      --config string        config file (default is $HOME/.config/equinix/equinix.yaml)
      --debug[=true|false]   Enable debug logging for HTTP requests
  -f, --format string        Format to use for output (json or yaml) (default "json")
```

### SEE ALSO

* [equinix fabric health](equinix_fabric_health.md)	 - Manage health resources

