## equinix smartview smart-view-assets-apis get-affected-asset

Retrieve affected customers assets hierarchy

### Synopsis

# This endpoint returns information regarding the affected assets of customers for a given asset identifier

Use --request flag to provide optional JSON payload fields.

```
equinix smartview smart-view-assets-apis get-affected-asset [flags]
```

### Options

```
      --account-no string       account-no field
      --asset-id string         asset-id field
      --classification string   classification field
  -h, --help[=true|false]       help for get-affected-asset
      --ibx string              ibx field
      --request string          JSON payload for additional optional fields not exposed as flags
```

### Options inherited from parent commands

```
      --config string        config file (default is $HOME/.config/equinix/equinix.yaml)
      --debug[=true|false]   Enable debug logging for HTTP requests
  -f, --format string        Format to use for output (json or yaml) (default "json")
```

### SEE ALSO

* [equinix smartview smart-view-assets-apis](equinix_smartview_smart-view-assets-apis.md)	 - Manage smart-view-assets-apis resources

