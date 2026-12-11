## equinix networkedge availability-and-metros get-accounts-with-status

List Accounts by Metro

### Synopsis

Gets accounts by metro. You must have an account in a metro to create a virtual device there. To create an account go to "accountCreateUrl".

Use --request flag to provide optional JSON payload fields.

```
equinix networkedge availability-and-metros get-accounts-with-status [flags]
```

### Options

```
      --account-ucm-id string   account-ucm-id field
  -h, --help[=true|false]       help for get-accounts-with-status
      --metro string            Metro region for which you want to check your account status (required)
      --request string          JSON payload for additional optional fields not exposed as flags
```

### Options inherited from parent commands

```
      --config string        config file (default is $HOME/.config/equinix/equinix.yaml)
      --debug[=true|false]   Enable debug logging for HTTP requests
  -f, --format string        Format to use for output (json or yaml) (default "json")
```

### SEE ALSO

* [equinix networkedge availability-and-metros](equinix_networkedge_availability-and-metros.md)	 - Manage availability-and-metros resources

