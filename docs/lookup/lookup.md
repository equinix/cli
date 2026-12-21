# equinix lookup lookup

Manage lookup resources

Commands for managing lookup resources in the API

## Global options

```
      --config string        config file (default is $HOME/.config/equinix/equinix.yaml)
      --debug[=true|false]   Enable debug logging for HTTP requests
  -f, --format string        Format to use for output (json or yaml) (default "json")
```

## Commands

| Command | Description |
| --- | --- |
| [get-locations-by-permission-code](#get-locations-by-permission-code) | Get Locations by permission code |
| [retrieve-all-patch-panels](#retrieve-all-patch-panels) | Retrieve all patch panels |
| [retrieve-list-of-connection-services](#retrieve-list-of-connection-services) | Retrieve list of connection services |
| [retrieve-list-of-providers](#retrieve-list-of-providers) | Retrieve list of providers |
| [retrieve-patch-panel-details](#retrieve-patch-panel-details) | Retrieve patch panel details |

## get-locations-by-permission-code

Get Locations by permission code

This method retrieves all the user’s IBX locations, accounts, cages and cabinets information according to their ordering permission. This includes A-side and Z-side location information for a cross connect order.

Use --request flag to provide optional JSON payload fields.

```
equinix lookup lookup get-locations-by-permission-code [flags]
```

**Options**

```
      --a-side-ibx string                a-side-ibx field
      --connection-service string        connection-service field
      --details[=true|false]             details field
      --ibxs string                      ibxs field (JSON or string)
      --permission-code string           permission-code field
      --provider-account-number string   provider-account-number field
      --request string                   JSON payload for additional optional fields not exposed as flags
```

## retrieve-all-patch-panels

Retrieve all patch panels

This method retrieves all available patch panels associated with a cabinet for a user with cross connects ordering permission.

Use --request flag to provide optional JSON payload fields.

```
equinix lookup lookup retrieve-all-patch-panels [flags]
```

**Options**

```
      --a-side-ibx string                a-side-ibx field
      --account-number string            account-number field
      --cabinet-id string                cabinet-id field
      --provider-account-number string   provider-account-number field
      --request string                   JSON payload for additional optional fields not exposed as flags
```

## retrieve-list-of-connection-services

Retrieve list of connection services

This method retrieves a list of supported connection services such as media types, protocol types, connector types and circuit counts.

Use --request flag to provide optional JSON payload fields.

```
equinix lookup lookup retrieve-list-of-connection-services [flags]
```

**Options**

```
      --ibx string       ibx field
      --request string   JSON payload for additional optional fields not exposed as flags
```

## retrieve-list-of-providers

Retrieve list of providers

This method retrieves all available cross connect service providers to a user with cross connects ordering permission.

Use --request flag to provide optional JSON payload fields.

```
equinix lookup lookup retrieve-list-of-providers [flags]
```

**Options**

```
      --account-number string   account-number field
      --cage-id string          cage-id field
      --request string          JSON payload for additional optional fields not exposed as flags
```

## retrieve-patch-panel-details

Retrieve patch panel details

This method retrieves details of a patch panel by its ID to a user with cross connects ordering permission.

Use --request flag to provide optional JSON payload fields.

```
equinix lookup lookup retrieve-patch-panel-details [flags]
```

**Options**

```
      --a-side-ibx string                a-side-ibx field
      --account-number string            account-number field
      --patch-panel-id string            ID of patch panel (required)
      --provider-account-number string   provider-account-number field
      --request string                   JSON payload for additional optional fields not exposed as flags
```
