## equinix networkedge device-backup-and-restore check-restore-analysis-of-backup-by-uuid

Checks Feasibility of Restore

### Synopsis

Checks the feasibility of restoring the backup of a virtual device. Authorization checks are performed on the users of this API.

Use --request flag to provide optional JSON payload fields.

```
equinix networkedge device-backup-and-restore check-restore-analysis-of-backup-by-uuid [flags]
```

### Options

```
      --backup-uuid string   backup-uuid field
  -h, --help[=true|false]    help for check-restore-analysis-of-backup-by-uuid
      --request string       JSON payload for additional optional fields not exposed as flags
      --uuid string          Unique ID of a device (required)
```

### Options inherited from parent commands

```
      --config string        config file (default is $HOME/.config/equinix/equinix.yaml)
      --debug[=true|false]   Enable debug logging for HTTP requests
  -f, --format string        Format to use for output (json or yaml) (default "json")
```

### SEE ALSO

* [equinix networkedge device-backup-and-restore](equinix_networkedge_device-backup-and-restore.md)	 - Manage device-backup-and-restore resources

