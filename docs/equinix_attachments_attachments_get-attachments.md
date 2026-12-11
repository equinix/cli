## equinix attachments attachments get-attachments

Get List of Attachments

### Synopsis

This method gets the metadata for multiple attachments. The response is paginated and will output limited number of records per page.

Use --request flag to provide optional JSON payload fields.

```
equinix attachments attachments get-attachments [flags]
```

### Options

```
      --attachment-ids string   attachment-ids field (JSON or string)
      --authorization string    authorization field
  -h, --help[=true|false]       help for get-attachments
      --limit int               limit field
      --offset int              offset field
      --request string          JSON payload for additional optional fields not exposed as flags
```

### Options inherited from parent commands

```
      --config string        config file (default is $HOME/.config/equinix/equinix.yaml)
      --debug[=true|false]   Enable debug logging for HTTP requests
  -f, --format string        Format to use for output (json or yaml) (default "json")
```

### SEE ALSO

* [equinix attachments attachments](equinix_attachments_attachments.md)	 - Manage attachments resources

