## equinix networkedge virtual-device get-interface-statistics-by-uuid

Get Interface Statistics

### Synopsis

Returns the throughput statistics of a device interface. Pass the unique Id of the device and the interface Id as path parameters.

Use --request flag to provide optional JSON payload fields.

```
equinix networkedge virtual-device get-interface-statistics-by-uuid [flags]
```

### Options

```
  -h, --help[=true|false]            help for get-interface-statistics-by-uuid
      --interface-id string          Interface Id (required)
      --request string               JSON payload for additional optional fields not exposed as flags
      --virtual-device-uuid string   Unique Id of a device (required)
```

### Options inherited from parent commands

```
      --config string        config file (default is $HOME/.config/equinix/equinix.yaml)
      --debug[=true|false]   Enable debug logging for HTTP requests
  -f, --format string        Format to use for output (json or yaml) (default "json")
```

### SEE ALSO

* [equinix networkedge virtual-device](equinix_networkedge_virtual-device.md)	 - Manage virtual-device resources

