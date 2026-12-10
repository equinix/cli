## equinix networkedge virtual-device get-virtual-device-by-uuid

Get Virtual Device By Uuid

### Synopsis

Returns the virtual device details of an existing device on the Network Edge platform. You must provide the unique ID of the existing device as a path parameter.

Use --request flag to provide optional JSON payload fields.

```
equinix networkedge virtual-device get-virtual-device-by-uuid [flags]
```

### Options

```
  -h, --help[=true|false]   help for get-virtual-device-by-uuid
      --request string      JSON payload for request body fields
      --uuid string         uuid (required)
```

### Options inherited from parent commands

```
      --config string        config file (default is $HOME/.config/equinix/equinix.yaml)
      --debug[=true|false]   Enable debug logging for HTTP requests
  -f, --format string        Format to use for output (json or yaml) (default "json")
```

### SEE ALSO

* [equinix networkedge virtual-device](equinix_networkedge_virtual-device.md)	 - Manage virtual-device resources

