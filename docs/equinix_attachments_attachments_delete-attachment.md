## equinix attachments attachments delete-attachment

Delete Attachment by Id

### Synopsis

This method deletes the attachment with a specific id value.

Use --request flag to provide optional JSON payload fields.

```
equinix attachments attachments delete-attachment [flags]
```

### Options

```
      --attachment-id string   The id of the attachment. (required)
      --authorization string   authorization field
  -h, --help[=true|false]      help for delete-attachment
      --request string         JSON payload for additional optional fields not exposed as flags
```

### Options inherited from parent commands

```
      --config string        config file (default is $HOME/.config/equinix/equinix.yaml)
      --debug[=true|false]   Enable debug logging for HTTP requests
  -f, --format string        Format to use for output (json or yaml) (default "json")
```

### SEE ALSO

* [equinix attachments attachments](equinix_attachments_attachments.md)	 - Manage attachments resources

