## equinix smartview smart-view-hierarchy-apis get-location-hierarchy

Retrieve the Location Hierarchy

### Synopsis

This endpoint returns the location hierarchy and provides data for invoking other APIs such as Environmental APIs that require location hierarchy information.

Use --request flag to provide optional JSON payload fields.

```
equinix smartview smart-view-hierarchy-apis get-location-hierarchy [flags]
```

### Options

```
      --account-no string   account-no field
  -h, --help[=true|false]   help for get-location-hierarchy
      --ibx string          ibx field
      --request string      JSON payload for additional optional fields not exposed as flags
```

### Options inherited from parent commands

```
      --config string        config file (default is $HOME/.config/equinix/equinix.yaml)
      --debug[=true|false]   Enable debug logging for HTTP requests
  -f, --format string        Format to use for output (json or yaml) (default "json")
```

### SEE ALSO

* [equinix smartview smart-view-hierarchy-apis](equinix_smartview_smart-view-hierarchy-apis.md)	 - Manage smart-view-hierarchy-apis resources

