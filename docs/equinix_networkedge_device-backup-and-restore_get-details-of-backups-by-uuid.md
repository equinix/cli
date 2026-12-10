## equinix networkedge device-backup-and-restore get-details-of-backups-by-uuid

Get Backups of Device By Uuid

### Synopsis

Returns the details of a backup by its unique ID. Authorization checks are performed on the users of this API.

Use --request flag to provide optional JSON payload fields.

```
equinix networkedge device-backup-and-restore get-details-of-backups-by-uuid [flags]
```

### Options

```
  -h, --help[=true|false]   help for get-details-of-backups-by-uuid
      --request string      JSON payload for request body fields
      --uuid string         Unique ID of a backup (required)
```

### Options inherited from parent commands

```
      --config string        config file (default is $HOME/.config/equinix/equinix.yaml)
      --debug[=true|false]   Enable debug logging for HTTP requests
  -f, --format string        Format to use for output (json or yaml) (default "json")
```

### SEE ALSO

* [equinix networkedge device-backup-and-restore](equinix_networkedge_device-backup-and-restore.md)	 - Manage device-backup-and-restore resources

