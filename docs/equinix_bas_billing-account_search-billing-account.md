## equinix bas billing-account search-billing-account

Get customer's billing accounts

### Synopsis

Get customer's billing accounts

Use --request flag to provide optional JSON payload fields.

```
equinix bas billing-account search-billing-account [flags]
```

### Options

```
  -h, --help[=true|false]                             help for search-billing-account
      --request string                                JSON payload for additional optional fields not exposed as flags
      --search-request-account-status string          List of account status to search. (JSON array)
      --search-request-additional-properties string   search-request-additional-properties (JSON)
      --search-request-ibx-code string                IBX where billing account can place order.
      --search-request-limit int                      Specifies the page size.
      --search-request-metro-code string              Metro where billing account can place order.
      --search-request-offset int                     Specifies where to start a page. It is the starting point of the collection returned from the server.
      --search-request-project-id string              Project id where billing account associated with.
```

### Options inherited from parent commands

```
      --config string        config file (default is $HOME/.config/equinix/equinix.yaml)
      --debug[=true|false]   Enable debug logging for HTTP requests
  -f, --format string        Format to use for output (json or yaml) (default "json")
```

### SEE ALSO

* [equinix bas billing-account](equinix_bas_billing-account.md)	 - Manage billing-account resources

