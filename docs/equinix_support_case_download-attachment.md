## equinix support case download-attachment

Download an attachment by case ID and attachment ID

### Synopsis

This endpoint is deprecated. Please use the [Download Attachment](/api-catalog/attachmentsv1/#tag/Attachments/operation/getAttachedFile) endpoint to download attachments. Deprecated

Use --request flag to provide optional JSON payload fields.

```
equinix support case download-attachment [flags]
```

### Options

```
      --attachment-id string   Attachment ID. (required)
      --case-id string         Case Number. (required)
  -h, --help[=true|false]      help for download-attachment
      --request string         JSON payload for request body fields
```

### Options inherited from parent commands

```
      --config string        config file (default is $HOME/.config/equinix/equinix.yaml)
      --debug[=true|false]   Enable debug logging for HTTP requests
  -f, --format string        Format to use for output (json or yaml) (default "json")
```

### SEE ALSO

* [equinix support case](equinix_support_case.md)	 - Manage case resources

