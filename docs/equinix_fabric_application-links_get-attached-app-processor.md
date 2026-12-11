## equinix fabric application-links get-attached-app-processor

Get attached App Processor for App Link

### Synopsis

This API provides ability to get an App Processor attached to an App Link.

Use --request flag to provide optional JSON payload fields.

```
equinix fabric application-links get-attached-app-processor [flags]
```

### Options

```
      --app-link-id string        App Link UUID (required)
      --app-processor-id string   App Processor UUID (required)
  -h, --help[=true|false]         help for get-attached-app-processor
      --request string            JSON payload for request body fields
```

### Options inherited from parent commands

```
      --config string        config file (default is $HOME/.config/equinix/equinix.yaml)
      --debug[=true|false]   Enable debug logging for HTTP requests
  -f, --format string        Format to use for output (json or yaml) (default "json")
```

### SEE ALSO

* [equinix fabric application-links](equinix_fabric_application-links.md)	 - Manage application-links resources

