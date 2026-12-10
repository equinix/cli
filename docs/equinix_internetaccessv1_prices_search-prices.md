## equinix internetaccessv1 prices search-prices

Search EIA prices

### Synopsis

Search Equinix Internet Access prices by criteria. Currency depends on the billing account. Internally prices are processed according to ISO 4217 standard. Prices are returned as numbers. If for any reason a product or its part is provided for free, then it will be listed in the response with a price of 0.

Use --request flag to provide optional JSON payload fields.

```
equinix internetaccessv1 prices search-prices [flags]
```

### Options

```
      --filter-body-additional-properties string          filter-body-additional-properties (JSON)
      --filter-body-filter-additional-properties string   filter-body-filter-additional-properties (JSON)
      --filter-body-filter-and string                     filter-body-filter-and (JSON array)
  -h, --help[=true|false]                                 help for search-prices
      --limit int                                         limit field
      --offset int                                        offset field
      --request string                                    JSON payload for additional optional fields not exposed as flags
```

### Options inherited from parent commands

```
      --config string        config file (default is $HOME/.config/equinix/equinix.yaml)
      --debug[=true|false]   Enable debug logging for HTTP requests
  -f, --format string        Format to use for output (json or yaml) (default "json")
```

### SEE ALSO

* [equinix internetaccessv1 prices](equinix_internetaccessv1_prices.md)	 - Manage prices resources

