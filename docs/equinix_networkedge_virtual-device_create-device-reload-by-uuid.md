## equinix networkedge virtual-device create-device-reload-by-uuid

Trigger Virtual Device Soft Reboot

### Synopsis

Triggers the soft reboot of a device. Please send the unique Id of the device as a path parameter.

Use --request flag to provide optional JSON payload fields.

```
equinix networkedge virtual-device create-device-reload-by-uuid [flags]
```

### Options

```
  -h, --help[=true|false]            help for create-device-reload-by-uuid
      --request string               JSON payload for request body fields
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

