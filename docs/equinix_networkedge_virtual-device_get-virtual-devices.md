## equinix networkedge virtual-device get-virtual-devices

Get Virtual Devices

### Synopsis

Returns all virtual devices available on the Network Edge platform.

Use --request flag to provide optional JSON payload fields.

```
equinix networkedge virtual-device get-virtual-devices [flags]
```

### Options

```
      --account-ucm-id string                         account-ucm-id field
  -h, --help[=true|false]                             help for get-virtual-devices
      --limit int                                     limit field
      --metro-code string                             metro-code field
      --offset int                                    offset field
      --project-ids string                            project-ids field
      --request string                                JSON payload for additional optional fields not exposed as flags
      --search-text string                            search-text field
      --show-only-sub-customer-devices[=true|false]   show-only-sub-customer-devices field
      --sort string                                   sort field (JSON or string)
      --status string                                 status field
```

### Options inherited from parent commands

```
      --config string        config file (default is $HOME/.config/equinix/equinix.yaml)
      --debug[=true|false]   Enable debug logging for HTTP requests
  -f, --format string        Format to use for output (json or yaml) (default "json")
```

### SEE ALSO

* [equinix networkedge virtual-device](equinix_networkedge_virtual-device.md)	 - Manage virtual-device resources

