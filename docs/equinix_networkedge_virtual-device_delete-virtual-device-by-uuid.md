## equinix networkedge virtual-device delete-virtual-device-by-uuid

Delete Virtual Device By Uuid

### Synopsis

Delete a virtual device. For some device types (e.g., Palo Alto devices), you also need to provide a deactivation key as a body parameter. For a device pair, the deleteRedundantDevice field must be marked True so we delete both the devices simultaneously.

Use --request flag to provide optional JSON payload fields.

```
equinix networkedge virtual-device delete-virtual-device-by-uuid [flags]
```

### Options

```
      --delete-redundant-device[=true|false]                   delete-redundant-device field
      --deletion-info-additional-properties string             deletion-info-additional-properties (JSON)
      --deletion-info-deactivation-key string                  If you do not provide a deactivation key for a Palo Alto BYOL device, you must contact your vendor to release the license.
      --deletion-info-secondary-additional-properties string   deletion-info-secondary-additional-properties (JSON)
      --deletion-info-secondary-deactivation-key string        Object that holds the secondary deactivation key for a redundant device. If you do not provide a deactivation key for a Palo Alto BYOL device, you must contact your vendor to release the license.
  -h, --help[=true|false]                                      help for delete-virtual-device-by-uuid
      --request string                                         JSON payload for additional optional fields not exposed as flags
      --uuid string                                            Unique Id of a Virtual Device (required)
```

### Options inherited from parent commands

```
      --config string        config file (default is $HOME/.config/equinix/equinix.yaml)
      --debug[=true|false]   Enable debug logging for HTTP requests
  -f, --format string        Format to use for output (json or yaml) (default "json")
```

### SEE ALSO

* [equinix networkedge virtual-device](equinix_networkedge_virtual-device.md)	 - Manage virtual-device resources

