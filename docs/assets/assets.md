# equinix assets assets

Manage assets resources

Commands for managing assets resources in the API

## Global options

```
      --config string        config file (default is $HOME/.config/equinix/equinix.yaml)
      --debug[=true|false]   Enable debug logging for HTTP requests
  -f, --format string        Format to use for output (json or yaml) (default "json")
```

## Commands

| Command | Description |
| --- | --- |
| [get-asset-by-id](#get-asset-by-id) | Get details of an asset |
| [search-assets](#search-assets) | Search permissible assets |

## get-asset-by-id

Get details of an asset

The Get assets by Id API returns all details for a specific asset from its identification number. The authorization token and content-type are the only headers that are passed to this API and a response is received based on the values passed.

Use --request flag to provide optional JSON payload fields.

```
equinix assets assets get-asset-by-id [flags]
```

**Options**

```
      --asset-id string        {assetId} identification number (required)
      --authorization string   authorization field
      --request string         JSON payload for additional optional fields not exposed as flags
```

## search-assets

Search permissible assets

The POST assets API returns all assets for a specific asset from search form. The authorization token and content-type are the only headers that are passed to this API and a response is received based on the values passed.

Use --request flag to provide optional JSON payload fields.

```
equinix assets assets search-assets [flags]
```

**Options**

```
      --authorization string                       authorization field
      --body-additional-properties string          body-additional-properties (JSON)
      --body-filter-additional-properties string   body-filter-additional-properties (JSON)
      --body-filter-cages string                   List of cages to be filtered. (JSON array)
      --body-filter-date-range string              body-filter-date-range (JSON)
      --body-filter-ibxs string                    List of IBX to be filtered. (JSON array)
      --body-filter-product-types string           List of product types to be filtered. (JSON array)
      --exact-match[=true|false]                   exact-match field
      --limit int                                  limit field
      --offset int                                 offset field
      --q string                                   q field
      --request string                             JSON payload for additional optional fields not exposed as flags
      --sorts string                               sorts field (JSON or string)
      --source string                              source field (JSON or string)
```
