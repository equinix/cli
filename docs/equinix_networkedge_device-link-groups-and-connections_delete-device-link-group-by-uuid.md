## equinix networkedge device-link-groups-and-connections delete-device-link-group-by-uuid

Delete Device Link By Uuid

### Synopsis

This method deletes a device link group. Authorization checks are performed on the users of this API.

Use --request flag to provide optional JSON payload fields.

```
equinix networkedge device-link-groups-and-connections delete-device-link-group-by-uuid [flags]
```

### Options

```
  -h, --help[=true|false]   help for delete-device-link-group-by-uuid
      --request string      JSON payload for request body fields
      --uuid string         Unique Id of a device link group. (required)
```

### Options inherited from parent commands

```
      --config string        config file (default is $HOME/.config/equinix/equinix.yaml)
      --debug[=true|false]   Enable debug logging for HTTP requests
  -f, --format string        Format to use for output (json or yaml) (default "json")
```

### SEE ALSO

* [equinix networkedge device-link-groups-and-connections](equinix_networkedge_device-link-groups-and-connections.md)	 - Manage device-link-groups-and-connections resources

