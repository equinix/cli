## equinix smartview smart-view-assets-apis post-current-tag-point

Retrieve current tag points data

### Synopsis

This endpoint fetches the latest read values for given tag points using given tag identifiers.

Use --request flag to provide optional JSON payload fields.

```
equinix smartview smart-view-assets-apis post-current-tag-point [flags]
```

### Options

```
      --current-tag-point-request-account-no string              customer account number
      --current-tag-point-request-additional-properties string   current-tag-point-request-additional-properties (JSON)
      --current-tag-point-request-ibx string                     ibx code
      --current-tag-point-request-tag-ids string                 current-tag-point-request-tag-ids (JSON array)
  -h, --help[=true|false]                                        help for post-current-tag-point
      --request string                                           JSON payload for additional optional fields not exposed as flags
```

### Options inherited from parent commands

```
      --config string        config file (default is $HOME/.config/equinix/equinix.yaml)
      --debug[=true|false]   Enable debug logging for HTTP requests
  -f, --format string        Format to use for output (json or yaml) (default "json")
```

### SEE ALSO

* [equinix smartview smart-view-assets-apis](equinix_smartview_smart-view-assets-apis.md)	 - Manage smart-view-assets-apis resources

