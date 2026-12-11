## equinix networkedge virtual-device update-additional-bandwidth-by-uuid

Update Additional Bandwidth of Virtual Device

### Synopsis

You can use this method to change or add additional bandwidth to a virtual device.

Use --request flag to provide optional JSON payload fields.

```
equinix networkedge virtual-device update-additional-bandwidth-by-uuid [flags]
```

### Options

```
  -h, --help[=true|false]                      help for update-additional-bandwidth-by-uuid
      --request string                         JSON payload for additional optional fields not exposed as flags
      --request-additional-bandwidth int       Additional bandwidth in Mbps.
      --request-additional-properties string   request-additional-properties (JSON)
      --uuid string                            The unique Id of a virtual device (required)
```

### Options inherited from parent commands

```
      --config string        config file (default is $HOME/.config/equinix/equinix.yaml)
      --debug[=true|false]   Enable debug logging for HTTP requests
  -f, --format string        Format to use for output (json or yaml) (default "json")
```

### SEE ALSO

* [equinix networkedge virtual-device](equinix_networkedge_virtual-device.md)	 - Manage virtual-device resources

