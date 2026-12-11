## equinix networkedge virtual-device get-virtual-device-interfaces-by-uuid

Get Device Interfaces

### Synopsis

Returns the status of the interfaces of a device. You must pass the unique Id of the device as a path parameter.

Use --request flag to provide optional JSON payload fields.

```
equinix networkedge virtual-device get-virtual-device-interfaces-by-uuid [flags]
```

### Options

```
  -h, --help[=true|false]   help for get-virtual-device-interfaces-by-uuid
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

