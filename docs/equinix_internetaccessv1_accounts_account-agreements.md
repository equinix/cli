## equinix internetaccessv1 accounts account-agreements

Lists account agreement statuses

### Synopsis

Account agreements for given account number.

Use --request flag to provide optional JSON payload fields.

```
equinix internetaccessv1 accounts account-agreements [flags]
```

### Options

```
      --account-number string   Number of account to search by (required)
  -h, --help[=true|false]       help for account-agreements
      --ibx string              ibx field
      --limit int               limit field
      --offset int              offset field
      --request string          JSON payload for additional optional fields not exposed as flags
```

### Options inherited from parent commands

```
      --config string        config file (default is $HOME/.config/equinix/equinix.yaml)
      --debug[=true|false]   Enable debug logging for HTTP requests
  -f, --format string        Format to use for output (json or yaml) (default "json")
```

### SEE ALSO

* [equinix internetaccessv1 accounts](equinix_internetaccessv1_accounts.md)	 - Manage accounts resources

