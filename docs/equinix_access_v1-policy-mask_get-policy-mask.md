## equinix access v1-policy-mask get-policy-mask

Get Policy Mask

### Synopsis

Allows a user to retrieve a project-scoped policy mask. Access is controlled by the mask. The auth token's access policy must allow `action:use/getPolicyMask`.

Use --request flag to provide optional JSON payload fields.

```
equinix access v1-policy-mask get-policy-mask [flags]
```

### Options

```
  -h, --help[=true|false]                                           help for get-policy-mask
      --policy-mask-id-string string                                policy-mask-id-string
      --project-id-list-grants-project-id-parameter-one-of string   project-id-list-grants-project-id-parameter-one-of
      --project-id-string string                                    project-id-string
      --request string                                              JSON payload for request body fields
```

### Options inherited from parent commands

```
      --config string        config file (default is $HOME/.config/equinix/equinix.yaml)
      --debug[=true|false]   Enable debug logging for HTTP requests
  -f, --format string        Format to use for output (json or yaml) (default "json")
```

### SEE ALSO

* [equinix access v1-policy-mask](equinix_access_v1-policy-mask.md)	 - Manage v1-policy-mask resources

