# equinix fabric tags

Manage tags resources

Commands for managing tags resources in the API

## Global options

```
      --config string        config file (default is $HOME/.config/equinix/equinix.yaml)
      --debug[=true|false]   Enable debug logging for HTTP requests
  -f, --format string        Format to use for output (json or yaml) (default "json")
```

## Commands

| Command | Description |
| --- | --- |
| [create-tag](#create-tag) | Create Tag |
| [get-tag-by-uuid](#get-tag-by-uuid) | Get Tag |
| [list-tags](#list-tags) | List Tags |

## create-tag

Create Tag

Create Tag for Equinix Fabric™

Use --request flag to provide optional JSON payload fields.

```
equinix fabric tags create-tag [flags]
```

**Options**

```
      --request string                             JSON payload for additional optional fields not exposed as flags
      --tag-request-additional-properties string   tag-request-additional-properties (JSON)
      --tag-request-display-name string            Display name of the Tag
      --tag-request-notifications string           tag-request-notifications (JSON array)
      --tag-request-type string                    Type of tag
```

## get-tag-by-uuid

Get Tag

Get Tag by UUID

Use --request flag to provide optional JSON payload fields.

```
equinix fabric tags get-tag-by-uuid [flags]
```

**Options**

```
      --request string   JSON payload for request body fields
      --uuid string      UUID of the Tag (required)
```

## list-tags

List Tags

Get all Tags

Use --request flag to provide optional JSON payload fields.

```
equinix fabric tags list-tags [flags]
```

**Options**

```
      --limit int        limit field
      --offset int       offset field
      --request string   JSON payload for additional optional fields not exposed as flags
      --type-_ string    type-_ field (JSON or string)
```
