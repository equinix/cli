# equinix smartview smart-view-assets-apis

Manage smart-view-assets-apis resources

Commands for managing smart-view-assets-apis resources in the API

## Global options

```
      --config string        config file (default is $HOME/.config/equinix/equinix.yaml)
      --debug[=true|false]   Enable debug logging for HTTP requests
  -f, --format string        Format to use for output (json or yaml) (default "json")
```

## Commands

| Command | Description |
| --- | --- |
| [get-affected-asset](#get-affected-asset) | Retrieve affected customers assets hierarchy |
| [get-asset](#get-asset) | Retrieve assets list information |
| [get-asset-details](#get-asset-details) | Retrieve details for an asset |
| [get-current-tag-point](#get-current-tag-point) | Retrieve latest tag point data |
| [post-asset-details](#post-asset-details) | Retrieve asset details |
| [post-current-tag-point](#post-current-tag-point) | Retrieve current tag points data |
| [search-asset](#search-asset) | Search for Assets matching the identifiers |

## get-affected-asset

Retrieve affected customers assets hierarchy

#### This endpoint returns information regarding the affected assets of customers for a given asset identifier

Use --request flag to provide optional JSON payload fields.

```
equinix smartview smart-view-assets-apis get-affected-asset [flags]
```

**Options**

```
      --account-no string       account-no field
      --asset-id string         asset-id field
      --classification string   classification field
      --ibx string              ibx field
      --request string          JSON payload for additional optional fields not exposed as flags
```

## get-asset

Retrieve assets list information

This endpoint returns information about asset in a hierarchical structure (category / template / asset) based on the input account number, IBX code, cage and asset classification (Electrical, Mechanical).

Use --request flag to provide optional JSON payload fields.

```
equinix smartview smart-view-assets-apis get-asset [flags]
```

**Options**

```
      --account-no string       account-no field
      --cages string            cages field (JSON or string)
      --classification string   classification field
      --ibx string              ibx field
      --request string          JSON payload for additional optional fields not exposed as flags
```

## get-asset-details

Retrieve details for an asset

This endpoint returns information about asset details including tag points lists for a given asset identifier.

Use --request flag to provide optional JSON payload fields.

```
equinix smartview smart-view-assets-apis get-asset-details [flags]
```

**Options**

```
      --account-no string       account-no field
      --asset-id string         asset-id field
      --classification string   classification field
      --ibx string              ibx field
      --request string          JSON payload for additional optional fields not exposed as flags
```

## get-current-tag-point

Retrieve latest tag point data

This endpoint fetches and provides the most recent tag point information for a given tag identifier.

Use --request flag to provide optional JSON payload fields.

```
equinix smartview smart-view-assets-apis get-current-tag-point [flags]
```

**Options**

```
      --account-no string   account-no field
      --ibx string          ibx field
      --request string      JSON payload for additional optional fields not exposed as flags
      --tagid string        tagid field
```

## post-asset-details

Retrieve asset details

This endpoint returns information about assets details including the assets tag points list for the given multiple asset identifiers.

Use --request flag to provide optional JSON payload fields.

```
equinix smartview smart-view-assets-apis post-asset-details [flags]
```

**Options**

```
      --asset-details-request-account-no string              customer account number
      --asset-details-request-additional-properties string   asset-details-request-additional-properties (JSON)
      --asset-details-request-asset-ids string               asset-details-request-asset-ids (JSON array)
      --asset-details-request-classification string          asset classification
      --asset-details-request-ibx string                     ibx code
      --request string                                       JSON payload for additional optional fields not exposed as flags
```

## post-current-tag-point

Retrieve current tag points data

This endpoint fetches the latest read values for given tag points using given tag identifiers.

Use --request flag to provide optional JSON payload fields.

```
equinix smartview smart-view-assets-apis post-current-tag-point [flags]
```

**Options**

```
      --current-tag-point-request-account-no string              customer account number
      --current-tag-point-request-additional-properties string   current-tag-point-request-additional-properties (JSON)
      --current-tag-point-request-ibx string                     ibx code
      --current-tag-point-request-tag-ids string                 current-tag-point-request-tag-ids (JSON array)
      --request string                                           JSON payload for additional optional fields not exposed as flags
```

## search-asset

Search for Assets matching the identifiers

This endpoint is used to search for assets using wild card search patterns matching the asset identifier.

Use --request flag to provide optional JSON payload fields.

```
equinix smartview smart-view-assets-apis search-asset [flags]
```

**Options**

```
      --account-no string      account-no field
      --ibx string             ibx field
      --request string         JSON payload for additional optional fields not exposed as flags
      --search-string string   search-string field
```
