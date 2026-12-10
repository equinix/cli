## equinix networkedge availability-and-metros upload-license

Upload License File

### Synopsis

In case you want to bring your own license (BYOL), you can use this API to post a license file before creating a virtual device.

Use --request flag to provide optional JSON payload fields.

```
equinix networkedge availability-and-metros upload-license [flags]
```

### Options

```
      --device-type-code string   device-type-code field
  -h, --help[=true|false]         help for upload-license
      --license-type string       license-type field
      --metro-code string         metro-code field
      --project-id string         project-id field
      --request string            JSON payload for additional optional fields not exposed as flags
```

### Options inherited from parent commands

```
      --config string        config file (default is $HOME/.config/equinix/equinix.yaml)
      --debug[=true|false]   Enable debug logging for HTTP requests
  -f, --format string        Format to use for output (json or yaml) (default "json")
```

### SEE ALSO

* [equinix networkedge availability-and-metros](equinix_networkedge_availability-and-metros.md)	 - Manage availability-and-metros resources

