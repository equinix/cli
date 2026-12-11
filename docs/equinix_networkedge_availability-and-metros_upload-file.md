## equinix networkedge availability-and-metros upload-file

Upload File

### Synopsis

Uploads a license or an initialization file. You can use this API to upload your bootstrap file generated from the Aviatrix controller portal. The response includes the unique ID of the uploaded file.

Use --request flag to provide optional JSON payload fields.

```
equinix networkedge availability-and-metros upload-file [flags]
```

### Options

```
      --device-management-type string   device-management-type field
      --device-type-code string         device-type-code field
  -h, --help[=true|false]               help for upload-file
      --license-type string             license-type field
      --metro-code string               metro-code field
      --process-type string             process-type field
      --request string                  JSON payload for additional optional fields not exposed as flags
```

### Options inherited from parent commands

```
      --config string        config file (default is $HOME/.config/equinix/equinix.yaml)
      --debug[=true|false]   Enable debug logging for HTTP requests
  -f, --format string        Format to use for output (json or yaml) (default "json")
```

### SEE ALSO

* [equinix networkedge availability-and-metros](equinix_networkedge_availability-and-metros.md)	 - Manage availability-and-metros resources

