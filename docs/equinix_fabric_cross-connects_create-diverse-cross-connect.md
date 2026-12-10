## equinix fabric cross-connects create-diverse-cross-connect

Create Diverse Cross Connect

### Synopsis

The API provides capability to create several Cross Connects in a single order - a diverse pair where the PRIMARY and the SECONDARY Cross Connect are placed at the same time, or multiple Cross Connects by sending one entry per Cross Connect.

Use --request flag to provide optional JSON payload fields.

```
equinix fabric cross-connects create-diverse-cross-connect [flags]
```

### Options

```
      --diverse-cross-connect-request-additional-properties string   diverse-cross-connect-request-additional-properties (JSON)
      --diverse-cross-connect-request-data string                    For a diverse pair, send two entries - one with redundancy.priority PRIMARY and one with SECONDARY - and omit redundancy.group, which Equinix assigns. (JSON array)
  -h, --help[=true|false]                                            help for create-diverse-cross-connect
      --request string                                               JSON payload for additional optional fields not exposed as flags
```

### Options inherited from parent commands

```
      --config string        config file (default is $HOME/.config/equinix/equinix.yaml)
      --debug[=true|false]   Enable debug logging for HTTP requests
  -f, --format string        Format to use for output (json or yaml) (default "json")
```

### SEE ALSO

* [equinix fabric cross-connects](equinix_fabric_cross-connects.md)	 - Manage cross-connects resources

