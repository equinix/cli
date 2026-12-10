## equinix networkedge availability-and-metros get-virtual-device-types

List Device Types

### Synopsis

Returns device types (e.g., routers and firewalls) that can be launched on the NE platform.

Use --request flag to provide optional JSON payload fields.

```
equinix networkedge availability-and-metros get-virtual-device-types [flags]
```

### Options

```
      --category string           category field
      --device-type-code string   device-type-code field
  -h, --help[=true|false]         help for get-virtual-device-types
      --limit int                 limit field
      --offset int                offset field
      --project-id string         project-id field
      --request string            JSON payload for additional optional fields not exposed as flags
```

### Options inherited from parent commands

```
      --config string        config file (default is $HOME/.config/equinix/equinix.yaml)
      --debug[=true|false]   Enable debug logging for HTTP requests
  -f, --format string        Format to use for output (json or yaml) (default "json")
```

### SEE ALSO

* [equinix networkedge availability-and-metros](equinix_networkedge_availability-and-metros.md)	 - Manage availability-and-metros resources

