## equinix fabric routing-protocols get-connection-routing-protocols

Get Routing Protocols

### Synopsis

This API provides capability to get Routing Protocols for connections

Use --request flag to provide optional JSON payload fields.

```
equinix fabric routing-protocols get-connection-routing-protocols [flags]
```

### Options

```
      --connection-id string   Connection Id (required)
  -h, --help[=true|false]      help for get-connection-routing-protocols
      --limit int              limit field
      --offset int             offset field
      --request string         JSON payload for additional optional fields not exposed as flags
```

### Options inherited from parent commands

```
      --config string        config file (default is $HOME/.config/equinix/equinix.yaml)
      --debug[=true|false]   Enable debug logging for HTTP requests
  -f, --format string        Format to use for output (json or yaml) (default "json")
```

### SEE ALSO

* [equinix fabric routing-protocols](equinix_fabric_routing-protocols.md)	 - Manage routing-protocols resources

