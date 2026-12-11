## equinix smartview streaming-subscription-api get-subscription-by-id

Retrieve subscription by ID

### Synopsis

This endpoint allows users to fetch details for a given streaming subscription for a given organization.

Use --request flag to provide optional JSON payload fields.

```
equinix smartview streaming-subscription-api get-subscription-by-id [flags]
```

### Options

```
  -h, --help[=true|false]   help for get-subscription-by-id
      --id string           id (required)
      --request string      JSON payload for request body fields
```

### Options inherited from parent commands

```
      --config string        config file (default is $HOME/.config/equinix/equinix.yaml)
      --debug[=true|false]   Enable debug logging for HTTP requests
  -f, --format string        Format to use for output (json or yaml) (default "json")
```

### SEE ALSO

* [equinix smartview streaming-subscription-api](equinix_smartview_streaming-subscription-api.md)	 - Manage streaming-subscription-api resources

