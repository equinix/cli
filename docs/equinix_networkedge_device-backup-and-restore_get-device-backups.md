## equinix networkedge device-backup-and-restore get-device-backups

Get Backups of Device

### Synopsis

Returns the backups of a virtual device. Authorization checks are performed on the users of this API.

Use --request flag to provide optional JSON payload fields.

```
equinix networkedge device-backup-and-restore get-device-backups [flags]
```

### Options

```
  -h, --help[=true|false]            help for get-device-backups
      --limit int                    limit field
      --offset int                   offset field
      --project-ids string           project-ids field
      --request string               JSON payload for additional optional fields not exposed as flags
      --status string                status field
      --virtual-device-uuid string   virtual-device-uuid field
```

### Options inherited from parent commands

```
      --config string        config file (default is $HOME/.config/equinix/equinix.yaml)
      --debug[=true|false]   Enable debug logging for HTTP requests
  -f, --format string        Format to use for output (json or yaml) (default "json")
```

### SEE ALSO

* [equinix networkedge device-backup-and-restore](equinix_networkedge_device-backup-and-restore.md)	 - Manage device-backup-and-restore resources

