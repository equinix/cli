## equinix smartview streaming-subscription-api delete-subscription-by-id

Delete subscription

### Synopsis

This endpoint allows users to delete and remove an existing streaming subscription for a given organization.

Use --request flag to provide optional JSON payload fields.

```
equinix smartview streaming-subscription-api delete-subscription-by-id [flags]
```

### Options

```
  -h, --help[=true|false]   help for delete-subscription-by-id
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

