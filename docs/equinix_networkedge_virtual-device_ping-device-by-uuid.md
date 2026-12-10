## equinix networkedge virtual-device ping-device-by-uuid

Ping Virtual Device

### Synopsis

Pings a virtual device to ensure it's reachable. At this point, you can only ping a few SELF-CONFIGURED devices.

Use --request flag to provide optional JSON payload fields.

```
equinix networkedge virtual-device ping-device-by-uuid [flags]
```

### Options

```
  -h, --help[=true|false]   help for ping-device-by-uuid
      --request string      JSON payload for request body fields
      --uuid string         Virtual Device unique Id (required)
```

### Options inherited from parent commands

```
      --config string        config file (default is $HOME/.config/equinix/equinix.yaml)
      --debug[=true|false]   Enable debug logging for HTTP requests
  -f, --format string        Format to use for output (json or yaml) (default "json")
```

### SEE ALSO

* [equinix networkedge virtual-device](equinix_networkedge_virtual-device.md)	 - Manage virtual-device resources

