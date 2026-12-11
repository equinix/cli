## equinix fabric streams get-stream-device

Get Network Edge Device

### Synopsis

This API provides capability to get a Network Edge Device and its interfaces attached to a stream

Use --request flag to provide optional JSON payload fields.

```
equinix fabric streams get-stream-device [flags]
```

### Options

```
      --device-id string    Network Edge Device UUID (required)
  -h, --help[=true|false]   help for get-stream-device
      --request string      JSON payload for request body fields
      --stream-id string    Stream UUID (required)
```

### Options inherited from parent commands

```
      --config string        config file (default is $HOME/.config/equinix/equinix.yaml)
      --debug[=true|false]   Enable debug logging for HTTP requests
  -f, --format string        Format to use for output (json or yaml) (default "json")
```

### SEE ALSO

* [equinix fabric streams](equinix_fabric_streams.md)	 - Manage streams resources

