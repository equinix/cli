## equinix assets assets get-asset-by-id

Get details of an asset

### Synopsis

The Get assets by Id API returns all details for a specific asset from its identification number. The authorization token and content-type are the only headers that are passed to this API and a response is received based on the values passed.

Use --request flag to provide optional JSON payload fields.

```
equinix assets assets get-asset-by-id [flags]
```

### Options

```
      --asset-id string        {assetId} identification number (required)
      --authorization string   authorization field
  -h, --help[=true|false]      help for get-asset-by-id
      --request string         JSON payload for additional optional fields not exposed as flags
```

### Options inherited from parent commands

```
      --config string        config file (default is $HOME/.config/equinix/equinix.yaml)
      --debug[=true|false]   Enable debug logging for HTTP requests
  -f, --format string        Format to use for output (json or yaml) (default "json")
```

### SEE ALSO

* [equinix assets assets](equinix_assets_assets.md)	 - Manage assets resources

