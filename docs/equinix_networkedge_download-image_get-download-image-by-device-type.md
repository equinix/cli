## equinix networkedge download-image get-download-image-by-device-type

Download an Image

### Synopsis

Returns a link to download image. You need to provide a device type and version as path parameters.

Use --request flag to provide optional JSON payload fields.

```
equinix networkedge download-image get-download-image-by-device-type [flags]
```

### Options

```
      --device-type string   Device type (required)
  -h, --help[=true|false]    help for get-download-image-by-device-type
      --request string       JSON payload for request body fields
      --version string       Version (required)
```

### Options inherited from parent commands

```
      --config string        config file (default is $HOME/.config/equinix/equinix.yaml)
      --debug[=true|false]   Enable debug logging for HTTP requests
  -f, --format string        Format to use for output (json or yaml) (default "json")
```

### SEE ALSO

* [equinix networkedge download-image](equinix_networkedge_download-image.md)	 - Manage download-image resources

