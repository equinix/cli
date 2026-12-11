## equinix fabric cloud-router-packages get-cloud-router-package-by-code

Get Package Details

### Synopsis

This API provides capability to retrieve user's Cloud Routers Package Details

Use --request flag to provide optional JSON payload fields.

```
equinix fabric cloud-router-packages get-cloud-router-package-by-code [flags]
```

### Options

```
  -h, --help[=true|false]            help for get-cloud-router-package-by-code
      --request string               JSON payload for request body fields
      --router-package-code string   assigned Cloud Router package identifier (required)
```

### Options inherited from parent commands

```
      --config string        config file (default is $HOME/.config/equinix/equinix.yaml)
      --debug[=true|false]   Enable debug logging for HTTP requests
  -f, --format string        Format to use for output (json or yaml) (default "json")
```

### SEE ALSO

* [equinix fabric cloud-router-packages](equinix_fabric_cloud-router-packages.md)	 - Manage cloud-router-packages resources

