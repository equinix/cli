## equinix internetaccessv1 accounts list-accounts

Lists accounts available for user within IBX

### Synopsis

List all accounts that are available for EIA ordering in a given IBX.

Use --request flag to provide optional JSON payload fields.

```
equinix internetaccessv1 accounts list-accounts [flags]
```

### Options

```
  -h, --help[=true|false]                   help for list-accounts
      --limit int                           limit field
      --offset int                          offset field
      --operational-units-ibxs-ibx string   operational-units-ibxs-ibx field
      --project-project-id string           project-project-id field
      --request string                      JSON payload for additional optional fields not exposed as flags
```

### Options inherited from parent commands

```
      --config string        config file (default is $HOME/.config/equinix/equinix.yaml)
      --debug[=true|false]   Enable debug logging for HTTP requests
  -f, --format string        Format to use for output (json or yaml) (default "json")
```

### SEE ALSO

* [equinix internetaccessv1 accounts](equinix_internetaccessv1_accounts.md)	 - Manage accounts resources

