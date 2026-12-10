## equinix networkedge device-backup-and-restore create-device-backup

Creates Device Backup

### Synopsis

Creates the backup of a virtual device. Authorization checks are performed on the users of this API.

Use --request flag to provide optional JSON payload fields.

```
equinix networkedge device-backup-and-restore create-device-backup [flags]
```

### Options

```
  -h, --help[=true|false]                      help for create-device-backup
      --request string                         JSON payload for additional optional fields not exposed as flags
      --request-additional-properties string   request-additional-properties (JSON)
      --request-device-uuid string             The unique Id of a virtual device.
      --request-name string                    The name of backup.
```

### Options inherited from parent commands

```
      --config string        config file (default is $HOME/.config/equinix/equinix.yaml)
      --debug[=true|false]   Enable debug logging for HTTP requests
  -f, --format string        Format to use for output (json or yaml) (default "json")
```

### SEE ALSO

* [equinix networkedge device-backup-and-restore](equinix_networkedge_device-backup-and-restore.md)	 - Manage device-backup-and-restore resources

