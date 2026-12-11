## equinix assets assets search-assets

Search permissible assets

### Synopsis

The POST assets API returns all assets for a specific asset from search form. The authorization token and content-type are the only headers that are passed to this API and a response is received based on the values passed.

Use --request flag to provide optional JSON payload fields.

```
equinix assets assets search-assets [flags]
```

### Options

```
      --authorization string                       authorization field
      --body-additional-properties string          body-additional-properties (JSON)
      --body-filter-additional-properties string   body-filter-additional-properties (JSON)
      --body-filter-cages string                   List of cages to be filtered. (JSON array)
      --body-filter-date-range string              body-filter-date-range (JSON)
      --body-filter-ibxs string                    List of IBX to be filtered. (JSON array)
      --body-filter-product-types string           List of product types to be filtered. (JSON array)
      --exact-match[=true|false]                   exact-match field
  -h, --help[=true|false]                          help for search-assets
      --limit int                                  limit field
      --offset int                                 offset field
      --q string                                   q field
      --request string                             JSON payload for additional optional fields not exposed as flags
      --sorts string                               sorts field (JSON or string)
      --source string                              source field (JSON or string)
```

### Options inherited from parent commands

```
      --config string        config file (default is $HOME/.config/equinix/equinix.yaml)
      --debug[=true|false]   Enable debug logging for HTTP requests
  -f, --format string        Format to use for output (json or yaml) (default "json")
```

### SEE ALSO

* [equinix assets assets](equinix_assets_assets.md)	 - Manage assets resources

