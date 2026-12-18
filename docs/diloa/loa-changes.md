# equinix diloa loa-changes

Manage loa-changes resources

Commands for managing loa-changes resources in the API

## Global options

```
      --config string        config file (default is $HOME/.config/equinix/equinix.yaml)
      --debug[=true|false]   Enable debug logging for HTTP requests
  -f, --format string        Format to use for output (json or yaml) (default "json")
```

## Commands

| Command | Description |
| --- | --- |
| [find-change-by-uuid](#find-change-by-uuid) | Get specified Digital LOA change |
| [find-changes-by-loa-uuid](#find-changes-by-loa-uuid) | Get specified Digital LOA changes |

## find-change-by-uuid

Get specified Digital LOA change

Returns details of a specified Digital LOA change.

Use --request flag to provide optional JSON payload fields.

```
equinix diloa loa-changes find-change-by-uuid [flags]
```

**Options**

```
      --change-uuid string   Digital LOA change unique identifier. (required)
      --request string       JSON payload for request body fields
      --uuid string          Digital LOA unique identifier. (required)
```

## find-changes-by-loa-uuid

Get specified Digital LOA changes

Returns a set of Digital LOA changes.

Use --request flag to provide optional JSON payload fields.

```
equinix diloa loa-changes find-changes-by-loa-uuid [flags]
```

**Options**

```
      --request string   JSON payload for request body fields
      --uuid string      Digital LOA unique identifier. (required)
```
