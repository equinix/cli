## equinix networkedge virtual-device get-device-reload-by-uuid

List Device Reload History By Uuid

### Synopsis

Returns the reload history of a device. Please send the unique Id of the device as a path parameter.

Use --request flag to provide optional JSON payload fields.

```
equinix networkedge virtual-device get-device-reload-by-uuid [flags]
```

### Options

```
  -h, --help[=true|false]            help for get-device-reload-by-uuid
      --limit int                    limit field
      --offset int                   offset field
      --request string               JSON payload for additional optional fields not exposed as flags
      --virtual-device-uuid string   Unique ID of a virtual device. (required)
```

### Options inherited from parent commands

```
      --config string        config file (default is $HOME/.config/equinix/equinix.yaml)
      --debug[=true|false]   Enable debug logging for HTTP requests
  -f, --format string        Format to use for output (json or yaml) (default "json")
```

### SEE ALSO

* [equinix networkedge virtual-device](equinix_networkedge_virtual-device.md)	 - Manage virtual-device resources

