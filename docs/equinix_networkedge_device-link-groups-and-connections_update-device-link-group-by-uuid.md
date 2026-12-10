## equinix networkedge device-link-groups-and-connections update-device-link-group-by-uuid

Update Device Link By Uuid

### Synopsis

Call this API to update a device link. Authorization checks are performed on the users of this API.

Use --request flag to provide optional JSON payload fields.

```
equinix networkedge device-link-groups-and-connections update-device-link-group-by-uuid [flags]
```

### Options

```
      --device-link-group-additional-properties string   device-link-group-additional-properties (JSON)
      --device-link-group-group-name string              Group name.
      --device-link-group-link-devices string            An array of devices to link. (JSON array)
      --device-link-group-metro-links string             An array of links. (JSON array)
      --device-link-group-redundancy-type string         device-link-group-redundancy-type
      --device-link-group-subnet string                  Subnet of the link group.
  -h, --help[=true|false]                                help for update-device-link-group-by-uuid
      --request string                                   JSON payload for additional optional fields not exposed as flags
      --uuid string                                      Unique Id of a device link group. (required)
```

### Options inherited from parent commands

```
      --config string        config file (default is $HOME/.config/equinix/equinix.yaml)
      --debug[=true|false]   Enable debug logging for HTTP requests
  -f, --format string        Format to use for output (json or yaml) (default "json")
```

### SEE ALSO

* [equinix networkedge device-link-groups-and-connections](equinix_networkedge_device-link-groups-and-connections.md)	 - Manage device-link-groups-and-connections resources

