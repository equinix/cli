# equinix fabric logos

Manage logos resources

Commands for managing logos resources in the API

## Global options

```
      --config string        config file (default is $HOME/.config/equinix/equinix.yaml)
      --debug[=true|false]   Enable debug logging for HTTP requests
  -f, --format string        Format to use for output (json or yaml) (default "json")
```

## Commands

| Command | Description |
| --- | --- |
| [create-logo](#create-logo) | Create Logo |
| [delete-logo-by-uuid](#delete-logo-by-uuid) | Delete Logo |
| [get-logo-by-uuid](#get-logo-by-uuid) | Get Logo |

## create-logo

Create Logo

Create Logo for Equinix Fabric™ Company Profile

Use --request flag to provide optional JSON payload fields.

```
equinix fabric logos create-logo [flags]
```

**Options**

```
      --description string   description field
      --name string          name field
      --request string       JSON payload for additional optional fields not exposed as flags
      --type-_ string        type-_ field
```

## delete-logo-by-uuid

Delete Logo

Delete Logo by UUID

Use --request flag to provide optional JSON payload fields.

```
equinix fabric logos delete-logo-by-uuid [flags]
```

**Options**

```
      --request string   JSON payload for request body fields
      --uuid string      UUID of the Logo (required)
```

## get-logo-by-uuid

Get Logo

Get Logo by UUID

Use --request flag to provide optional JSON payload fields.

```
equinix fabric logos get-logo-by-uuid [flags]
```

**Options**

```
      --request string   JSON payload for request body fields
      --uuid string      UUID of the Logo (required)
```
