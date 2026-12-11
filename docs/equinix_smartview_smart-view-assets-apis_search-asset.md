## equinix smartview smart-view-assets-apis search-asset

Search for Assets matching the identifiers

### Synopsis

This endpoint is used to search for assets using wild card search patterns matching the asset identifier.

Use --request flag to provide optional JSON payload fields.

```
equinix smartview smart-view-assets-apis search-asset [flags]
```

### Options

```
      --account-no string      account-no field
  -h, --help[=true|false]      help for search-asset
      --ibx string             ibx field
      --request string         JSON payload for additional optional fields not exposed as flags
      --search-string string   search-string field
```

### Options inherited from parent commands

```
      --config string        config file (default is $HOME/.config/equinix/equinix.yaml)
      --debug[=true|false]   Enable debug logging for HTTP requests
  -f, --format string        Format to use for output (json or yaml) (default "json")
```

### SEE ALSO

* [equinix smartview smart-view-assets-apis](equinix_smartview_smart-view-assets-apis.md)	 - Manage smart-view-assets-apis resources

