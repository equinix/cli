## equinix networkedge availability-and-metros upload-license-for-device

Upload License for a Virtual Device

### Synopsis

In case you want to bring your own license and have already created a virtual device, use this API to post a license file. You can also use this API to renew a license that is about to expire.

Use --request flag to provide optional JSON payload fields.

```
equinix networkedge availability-and-metros upload-license-for-device [flags]
```

### Options

```
  -h, --help[=true|false]   help for upload-license-for-device
      --project-id string   project-id field
      --request string      JSON payload for additional optional fields not exposed as flags
      --uuid string         Unique Id of a virtual device (required)
```

### Options inherited from parent commands

```
      --config string        config file (default is $HOME/.config/equinix/equinix.yaml)
      --debug[=true|false]   Enable debug logging for HTTP requests
  -f, --format string        Format to use for output (json or yaml) (default "json")
```

### SEE ALSO

* [equinix networkedge availability-and-metros](equinix_networkedge_availability-and-metros.md)	 - Manage availability-and-metros resources

