## equinix networkedge device-link-groups-and-connections create-device-link-group

Create Device Link

### Synopsis

Call this API to create a device link between virtual devices. You can include any devices that are registered and provisioned.

Use --request flag to provide optional JSON payload fields.

```
equinix networkedge device-link-groups-and-connections create-device-link-group [flags]
```

### Options

```
      --device-link-group-additional-properties string   device-link-group-additional-properties (JSON)
      --device-link-group-group-name string              Group name.
      --device-link-group-link-devices string            An array of devices to link. (JSON array)
      --device-link-group-metro-links string             An array of links. (JSON array)
      --device-link-group-redundancy-type string         device-link-group-redundancy-type
      --device-link-group-subnet string                  Subnet of the link group.
  -h, --help[=true|false]                                help for create-device-link-group
      --request string                                   JSON payload for additional optional fields not exposed as flags
```

### Options inherited from parent commands

```
      --config string        config file (default is $HOME/.config/equinix/equinix.yaml)
      --debug[=true|false]   Enable debug logging for HTTP requests
  -f, --format string        Format to use for output (json or yaml) (default "json")
```

### SEE ALSO

* [equinix networkedge device-link-groups-and-connections](equinix_networkedge_device-link-groups-and-connections.md)	 - Manage device-link-groups-and-connections resources

