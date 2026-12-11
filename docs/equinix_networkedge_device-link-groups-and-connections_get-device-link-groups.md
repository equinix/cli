## equinix networkedge device-link-groups-and-connections get-device-link-groups

Get Device Links

### Synopsis

This method returns device links. You can link any two or more devices that are registered and provisioned.

Use --request flag to provide optional JSON payload fields.

```
equinix networkedge device-link-groups-and-connections get-device-link-groups [flags]
```

### Options

```
      --account-ucm-id string        account-ucm-id field
      --group-name string            group-name field
      --group-uuid string            group-uuid field
  -h, --help[=true|false]            help for get-device-link-groups
      --limit int                    limit field
      --metro string                 metro field
      --offset int                   offset field
      --project-ids string           project-ids field
      --request string               JSON payload for additional optional fields not exposed as flags
      --virtual-device-uuid string   virtual-device-uuid field
```

### Options inherited from parent commands

```
      --config string        config file (default is $HOME/.config/equinix/equinix.yaml)
      --debug[=true|false]   Enable debug logging for HTTP requests
  -f, --format string        Format to use for output (json or yaml) (default "json")
```

### SEE ALSO

* [equinix networkedge device-link-groups-and-connections](equinix_networkedge_device-link-groups-and-connections.md)	 - Manage device-link-groups-and-connections resources

