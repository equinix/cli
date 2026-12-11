## equinix networkedge availability-and-metros create-agreement

Create an agreement

### Synopsis

Call this API to post an agreement. The authorization token and content-type are the only headers that are passed to this API and a response is received based on the values passed.

Use --request flag to provide optional JSON payload fields.

```
equinix networkedge availability-and-metros create-agreement [flags]
```

### Options

```
      --agreement-accept-request-account-number string          Account number.
      --agreement-accept-request-additional-properties string   agreement-accept-request-additional-properties (JSON)
      --agreement-accept-request-apttus-id string               The version number of the agreement.
  -h, --help[=true|false]                                       help for create-agreement
      --request string                                          JSON payload for additional optional fields not exposed as flags
```

### Options inherited from parent commands

```
      --config string        config file (default is $HOME/.config/equinix/equinix.yaml)
      --debug[=true|false]   Enable debug logging for HTTP requests
  -f, --format string        Format to use for output (json or yaml) (default "json")
```

### SEE ALSO

* [equinix networkedge availability-and-metros](equinix_networkedge_availability-and-metros.md)	 - Manage availability-and-metros resources

