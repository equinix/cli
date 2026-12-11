## equinix networkedge availability-and-metros get-metros

List Available Metros

### Synopsis

Gets the available list of metros where NE platform is available. Please note that an account must be created for each country where virtual devices are being purchased.

Use --request flag to provide optional JSON payload fields.

```
equinix networkedge availability-and-metros get-metros [flags]
```

### Options

```
  -h, --help[=true|false]   help for get-metros
      --limit int           limit field
      --offset int          offset field
      --region string       region field
      --request string      JSON payload for additional optional fields not exposed as flags
```

### Options inherited from parent commands

```
      --config string        config file (default is $HOME/.config/equinix/equinix.yaml)
      --debug[=true|false]   Enable debug logging for HTTP requests
  -f, --format string        Format to use for output (json or yaml) (default "json")
```

### SEE ALSO

* [equinix networkedge availability-and-metros](equinix_networkedge_availability-and-metros.md)	 - Manage availability-and-metros resources

