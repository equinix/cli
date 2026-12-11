## equinix fabric application-links attach-app-processor-to-app-link

Attach Processor to Link

### Synopsis

This API provides ability to attach an App Processor to an App Link.

Use --request flag to provide optional JSON payload fields.

```
equinix fabric application-links attach-app-processor-to-app-link [flags]
```

### Options

```
      --app-link-attach-processor-request-additional-properties string   app-link-attach-processor-request-additional-properties (JSON)
      --app-link-attach-processor-request-config string                  Base64-encoded configuration for the processor attachment
      --app-link-id string                                               App Link UUID (required)
      --app-processor-id string                                          App Processor UUID (required)
  -h, --help[=true|false]                                                help for attach-app-processor-to-app-link
      --request string                                                   JSON payload for additional optional fields not exposed as flags
```

### Options inherited from parent commands

```
      --config string        config file (default is $HOME/.config/equinix/equinix.yaml)
      --debug[=true|false]   Enable debug logging for HTTP requests
  -f, --format string        Format to use for output (json or yaml) (default "json")
```

### SEE ALSO

* [equinix fabric application-links](equinix_fabric_application-links.md)	 - Manage application-links resources

