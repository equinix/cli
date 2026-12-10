## equinix networkedge download-image get-downloadable-images-by-device-type

Get Downloadable Images

### Synopsis

Returns the downloadable images of a device type. Pass any device type as a path parameter to get the list of downloadable images.

Use --request flag to provide optional JSON payload fields.

```
equinix networkedge download-image get-downloadable-images-by-device-type [flags]
```

### Options

```
      --device-type string   Device type (required)
  -h, --help[=true|false]    help for get-downloadable-images-by-device-type
      --request string       JSON payload for request body fields
```

### Options inherited from parent commands

```
      --config string        config file (default is $HOME/.config/equinix/equinix.yaml)
      --debug[=true|false]   Enable debug logging for HTTP requests
  -f, --format string        Format to use for output (json or yaml) (default "json")
```

### SEE ALSO

* [equinix networkedge download-image](equinix_networkedge_download-image.md)	 - Manage download-image resources

