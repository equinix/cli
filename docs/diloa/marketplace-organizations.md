# equinix diloa marketplace-organizations

Manage marketplace-organizations resources

Commands for managing marketplace-organizations resources in the API

## Global options

```
      --config string        config file (default is $HOME/.config/equinix/equinix.yaml)
      --debug[=true|false]   Enable debug logging for HTTP requests
  -f, --format string        Format to use for output (json or yaml) (default "json")
```

## Commands

| Command | Description |
| --- | --- |
| [find-organizations](#find-organizations) | Marketplace organizations selection |

## find-organizations

Marketplace organizations selection

Search organizations available in a given IBX data center.

Use --request flag to provide optional JSON payload fields.

```
equinix diloa marketplace-organizations find-organizations [flags]
```

**Options**

```
      --location-ibx string   location-ibx field
      --product-type string   product-type field (JSON or string)
      --request string        JSON payload for additional optional fields not exposed as flags
```
