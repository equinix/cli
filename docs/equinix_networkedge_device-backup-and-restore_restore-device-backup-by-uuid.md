## equinix networkedge device-backup-and-restore restore-device-backup-by-uuid

Restores a backup

### Synopsis

Restores any backup of a device. Authorization checks are performed on users of this API.

Use --request flag to provide optional JSON payload fields.

```
equinix networkedge device-backup-and-restore restore-device-backup-by-uuid [flags]
```

### Options

```
  -h, --help[=true|false]                      help for restore-device-backup-by-uuid
      --request string                         JSON payload for additional optional fields not exposed as flags
      --request-additional-properties string   request-additional-properties (JSON)
      --request-name string                    The name of backup.
      --uuid string                            Unique ID of a backup (required)
```

### Options inherited from parent commands

```
      --config string        config file (default is $HOME/.config/equinix/equinix.yaml)
      --debug[=true|false]   Enable debug logging for HTTP requests
  -f, --format string        Format to use for output (json or yaml) (default "json")
```

### SEE ALSO

* [equinix networkedge device-backup-and-restore](equinix_networkedge_device-backup-and-restore.md)	 - Manage device-backup-and-restore resources

