## equinix smartview smart-view-assets-apis get-asset

Retrieve assets list information

### Synopsis

This endpoint returns information about asset in a hierarchical structure (category / template / asset) based on the input account number, IBX code, cage and asset classification (Electrical, Mechanical).

Use --request flag to provide optional JSON payload fields.

```
equinix smartview smart-view-assets-apis get-asset [flags]
```

### Options

```
      --account-no string       account-no field
      --cages string            cages field (JSON or string)
      --classification string   classification field
  -h, --help[=true|false]       help for get-asset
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

