# equinix diloa user-profile

Manage user-profile resources

Commands for managing user-profile resources in the API

## Global options

```
      --config string        config file (default is $HOME/.config/equinix/equinix.yaml)
      --debug[=true|false]   Enable debug logging for HTTP requests
  -f, --format string        Format to use for output (json or yaml) (default "json")
```

## Commands

| Command | Description |
| --- | --- |
| [get-beta-terms-agreement](#get-beta-terms-agreement) | Get beta terms agreement |
| [update-beta-terms-agreement](#update-beta-terms-agreement) | Update beta terms agreement |

## get-beta-terms-agreement

Get beta terms agreement

Returns information whether the user has accepted beta terms agreement.

Use --request flag to provide optional JSON payload fields.

```
equinix diloa user-profile get-beta-terms-agreement [flags]
```

**Options**

```
      --request string   JSON payload for request body fields
```

## update-beta-terms-agreement

Update beta terms agreement

Updates beta terms agreement for current user.

Use --request flag to provide optional JSON payload fields.

```
equinix diloa user-profile update-beta-terms-agreement [flags]
```

**Options**

```
      --beta-terms-agreement-additional-properties string      beta-terms-agreement-additional-properties (JSON)
      --beta-terms-agreement-agreement-accepted[=true|false]   User-accepted beta terms.
      --request string                                         JSON payload for additional optional fields not exposed as flags
```
