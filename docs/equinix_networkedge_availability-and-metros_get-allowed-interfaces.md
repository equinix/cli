## equinix networkedge availability-and-metros get-allowed-interfaces

List Allowed Interfaces

### Synopsis

Returns the interface details for a device type with a chosen configuration. You must pass the device type as the path parameter.

Use --request flag to provide optional JSON payload fields.

```
equinix networkedge availability-and-metros get-allowed-interfaces [flags]
```

### Options

```
      --cluster[=true|false]            cluster field
      --connectivity string             connectivity field
      --core int                        core field
      --device-management-type string   device-management-type field
      --device-type string              VM. (required)
      --flavor string                   flavor field
  -h, --help[=true|false]               help for get-allowed-interfaces
      --memory int                      memory field
      --mode string                     mode field
      --request string                  JSON payload for additional optional fields not exposed as flags
      --sdwan[=true|false]              sdwan field
      --software-pkg string             software-pkg field
      --unit string                     unit field
      --version string                  version field
```

### Options inherited from parent commands

```
      --config string        config file (default is $HOME/.config/equinix/equinix.yaml)
      --debug[=true|false]   Enable debug logging for HTTP requests
  -f, --format string        Format to use for output (json or yaml) (default "json")
```

### SEE ALSO

* [equinix networkedge availability-and-metros](equinix_networkedge_availability-and-metros.md)	 - Manage availability-and-metros resources

