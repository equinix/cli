## equinix networkedge availability-and-metros update-license-token

Update License Token/ID/Code

### Synopsis

If you want to bring your own license (BYOL), you can use this API to post or update a license token after a virtual device is created.

Use --request flag to provide optional JSON payload fields.

```
equinix networkedge availability-and-metros update-license-token [flags]
```

### Options

```
  -h, --help[=true|false]                      help for update-license-token
      --request string                         JSON payload for additional optional fields not exposed as flags
      --request-additional-properties string   request-additional-properties (JSON)
      --request-token string                   request-token
      --uuid string                            Unique Id of a virtual device (required)
```

### Options inherited from parent commands

```
      --config string        config file (default is $HOME/.config/equinix/equinix.yaml)
      --debug[=true|false]   Enable debug logging for HTTP requests
  -f, --format string        Format to use for output (json or yaml) (default "json")
```

### SEE ALSO

* [equinix networkedge availability-and-metros](equinix_networkedge_availability-and-metros.md)	 - Manage availability-and-metros resources

