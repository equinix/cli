# equinix diloa private-beta-access

Manage private-beta-access resources

Commands for managing private-beta-access resources in the API

## Global options

```
      --config string        config file (default is $HOME/.config/equinix/equinix.yaml)
      --debug[=true|false]   Enable debug logging for HTTP requests
  -f, --format string        Format to use for output (json or yaml) (default "json")
```

## Commands

| Command | Description |
| --- | --- |
| [create-private-beta-access-request](#create-private-beta-access-request) | Create private beta access request |
| [is-private-beta-allowed](#is-private-beta-allowed) | Check private beta permission |

## create-private-beta-access-request

Create private beta access request

Creates a request for an access to private beta Digital LOA Manager.

Use --request flag to provide optional JSON payload fields.

```
equinix diloa private-beta-access create-private-beta-access-request [flags]
```

**Options**

```
      --private-beta-access-request-additional-properties string   private-beta-access-request-additional-properties (JSON)
      --private-beta-access-request-company-name string            Name of the company of user submitting a request.
      --private-beta-access-request-email string                   Email of the user submitting a request.
      --request string                                             JSON payload for additional optional fields not exposed as flags
```

## is-private-beta-allowed

Check private beta permission

Checks if the user is authorized to use Digital LOA Manager private beta.

Use --request flag to provide optional JSON payload fields.

```
equinix diloa private-beta-access is-private-beta-allowed [flags]
```

**Options**

```
      --request string   JSON payload for request body fields
```
