# equinix diloa loa-requests

Manage loa-requests resources

Commands for managing loa-requests resources in the API

## Global options

```
      --config string        config file (default is $HOME/.config/equinix/equinix.yaml)
      --debug[=true|false]   Enable debug logging for HTTP requests
  -f, --format string        Format to use for output (json or yaml) (default "json")
```

## Commands

| Command | Description |
| --- | --- |
| [create-request](#create-request) | Create Digital LOA Request |

## create-request

Create Digital LOA Request

Creates a Digital LOA request.

Use --request flag to provide optional JSON payload fields.

```
equinix diloa loa-requests create-request [flags]
```

**Options**

```
      --create-loa-request-additional-properties string             create-loa-request-additional-properties (JSON)
      --create-loa-request-ibx string                               IBX data center identifier.
      --create-loa-request-notes string                             Additional information to be considered.
      --create-loa-request-provider-additional-properties string    create-loa-request-provider-additional-properties (JSON)
      --create-loa-request-provider-type string                     create-loa-request-provider-type
      --create-loa-request-requested-number int                     Number of requested connections.
      --create-loa-request-requestor-additional-properties string   create-loa-request-requestor-additional-properties (JSON)
      --create-loa-request-requestor-contacts string                Organization contact information. (JSON array)
      --request string                                              JSON payload for additional optional fields not exposed as flags
```
