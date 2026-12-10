## equinix smartview smart-view-assets-apis post-asset-details

Retrieve asset details

### Synopsis

This endpoint returns information about assets details including the assets tag points list for the given multiple asset identifiers.

Use --request flag to provide optional JSON payload fields.

```
equinix smartview smart-view-assets-apis post-asset-details [flags]
```

### Options

```
      --asset-details-request-account-no string              customer account number
      --asset-details-request-additional-properties string   asset-details-request-additional-properties (JSON)
      --asset-details-request-asset-ids string               asset-details-request-asset-ids (JSON array)
      --asset-details-request-classification string          asset classification
      --asset-details-request-ibx string                     ibx code
  -h, --help[=true|false]                                    help for post-asset-details
      --request string                                       JSON payload for additional optional fields not exposed as flags
```

### Options inherited from parent commands

```
      --config string        config file (default is $HOME/.config/equinix/equinix.yaml)
      --debug[=true|false]   Enable debug logging for HTTP requests
  -f, --format string        Format to use for output (json or yaml) (default "json")
```

### SEE ALSO

* [equinix smartview smart-view-assets-apis](equinix_smartview_smart-view-assets-apis.md)	 - Manage smart-view-assets-apis resources

