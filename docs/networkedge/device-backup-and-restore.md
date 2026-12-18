# equinix networkedge device-backup-and-restore

Manage device-backup-and-restore resources

Commands for managing device-backup-and-restore resources in the API

## Global options

```
      --config string        config file (default is $HOME/.config/equinix/equinix.yaml)
      --debug[=true|false]   Enable debug logging for HTTP requests
  -f, --format string        Format to use for output (json or yaml) (default "json")
```

## Commands

| Command | Description |
| --- | --- |
| [check-restore-analysis-of-backup-by-uuid](#check-restore-analysis-of-backup-by-uuid) | Checks Feasibility of Restore |
| [create-device-backup](#create-device-backup) | Creates Device Backup |
| [delete-device-backup-by-uuid](#delete-device-backup-by-uuid) | Delete Backup of Device |
| [download-device-backup-by-uuid](#download-device-backup-by-uuid) | Download a Backup |
| [get-details-of-backups-by-uuid](#get-details-of-backups-by-uuid) | Get Backups of Device By Uuid |
| [get-device-backups](#get-device-backups) | Get Backups of Device |
| [restore-device-backup-by-uuid](#restore-device-backup-by-uuid) | Restores a backup |
| [update-device-backup-by-uuid](#update-device-backup-by-uuid) | Update Device Backup |

## check-restore-analysis-of-backup-by-uuid

Checks Feasibility of Restore

Checks the feasibility of restoring the backup of a virtual device. Authorization checks are performed on the users of this API.

Use --request flag to provide optional JSON payload fields.

```
equinix networkedge device-backup-and-restore check-restore-analysis-of-backup-by-uuid [flags]
```

**Options**

```
      --backup-uuid string   backup-uuid field
      --request string       JSON payload for additional optional fields not exposed as flags
      --uuid string          Unique ID of a device (required)
```

## create-device-backup

Creates Device Backup

Creates the backup of a virtual device. Authorization checks are performed on the users of this API.

Use --request flag to provide optional JSON payload fields.

```
equinix networkedge device-backup-and-restore create-device-backup [flags]
```

**Options**

```
      --request string                         JSON payload for additional optional fields not exposed as flags
      --request-additional-properties string   request-additional-properties (JSON)
      --request-device-uuid string             The unique Id of a virtual device.
      --request-name string                    The name of backup.
```

## delete-device-backup-by-uuid

Delete Backup of Device

Deletes a backup by its unique ID. Authorization checks are performed on users of this API.

Use --request flag to provide optional JSON payload fields.

```
equinix networkedge device-backup-and-restore delete-device-backup-by-uuid [flags]
```

**Options**

```
      --request string   JSON payload for request body fields
      --uuid string      Unique Id a backup (required)
```

## download-device-backup-by-uuid

Download a Backup

Downloads the backup of a device by its backup ID. Authorization checks are performed on the users of this API.

Use --request flag to provide optional JSON payload fields.

```
equinix networkedge device-backup-and-restore download-device-backup-by-uuid [flags]
```

**Options**

```
      --request string   JSON payload for request body fields
      --uuid string      Unique ID of a backup (required)
```

## get-details-of-backups-by-uuid

Get Backups of Device By Uuid

Returns the details of a backup by its unique ID. Authorization checks are performed on the users of this API.

Use --request flag to provide optional JSON payload fields.

```
equinix networkedge device-backup-and-restore get-details-of-backups-by-uuid [flags]
```

**Options**

```
      --request string   JSON payload for request body fields
      --uuid string      Unique ID of a backup (required)
```

## get-device-backups

Get Backups of Device

Returns the backups of a virtual device. Authorization checks are performed on the users of this API.

Use --request flag to provide optional JSON payload fields.

```
equinix networkedge device-backup-and-restore get-device-backups [flags]
```

**Options**

```
      --limit int                    limit field
      --offset int                   offset field
      --project-ids string           project-ids field
      --request string               JSON payload for additional optional fields not exposed as flags
      --status string                status field
      --virtual-device-uuid string   virtual-device-uuid field
```

## restore-device-backup-by-uuid

Restores a backup

Restores any backup of a device. Authorization checks are performed on users of this API.

Use --request flag to provide optional JSON payload fields.

```
equinix networkedge device-backup-and-restore restore-device-backup-by-uuid [flags]
```

**Options**

```
      --request string                         JSON payload for additional optional fields not exposed as flags
      --request-additional-properties string   request-additional-properties (JSON)
      --request-name string                    The name of backup.
      --uuid string                            Unique ID of a backup (required)
```

## update-device-backup-by-uuid

Update Device Backup

Updates the name of a backup. Authorization checks are performed on users of this API.

Use --request flag to provide optional JSON payload fields.

```
equinix networkedge device-backup-and-restore update-device-backup-by-uuid [flags]
```

**Options**

```
      --request string                         JSON payload for additional optional fields not exposed as flags
      --request-additional-properties string   request-additional-properties (JSON)
      --request-name string                    The name of backup.
      --uuid string                            Unique ID of a backup (required)
```
