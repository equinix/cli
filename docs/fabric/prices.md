# equinix fabric prices

Manage prices resources

Commands for managing prices resources in the API

## Global options

```
      --config string        config file (default is $HOME/.config/equinix/equinix.yaml)
      --debug[=true|false]   Enable debug logging for HTTP requests
  -f, --format string        Format to use for output (json or yaml) (default "json")
```

## Commands

| Command | Description |
| --- | --- |
| [search-prices](#search-prices) | Search Prices |

## search-prices

Search Prices

Search prices by search criteria

Use --request flag to provide optional JSON payload fields.

```
equinix fabric prices search-prices [flags]
```

**Options**

```
      --filter-body-additional-properties string          filter-body-additional-properties (JSON)
      --filter-body-filter-additional-properties string   filter-body-filter-additional-properties (JSON)
      --filter-body-filter-and string                     filter-body-filter-and (JSON array)
      --filter-body-filter-operator string                filter-body-filter-operator
      --filter-body-filter-or string                      filter-body-filter-or (JSON array)
      --filter-body-filter-property string                filter-body-filter-property
      --filter-body-filter-values string                  filter-body-filter-values (JSON array)
      --request string                                    JSON payload for additional optional fields not exposed as flags
```
