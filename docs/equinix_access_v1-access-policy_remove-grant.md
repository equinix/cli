## equinix access v1-access-policy remove-grant

Remove Grant

### Synopsis

Allows a user to remove an external grant from an access policy including a managed policy. Access to this operation is controlled by the access policy being accessed. The auth token's access policy must allow `action:use/removeGrant`.

Use --request flag to provide optional JSON payload fields.

```
equinix access v1-access-policy remove-grant [flags]
```

### Options

```
      --access-policy-id-list-grants-access-policy-id-parameter-one-of-string string   access-policy-id-list-grants-access-policy-id-parameter-one-of-string
      --access-policy-id-string string                                                 access-policy-id-string
      --grant-id string                                                                Uniquely identifies an access policy grant. Callers may URL encode this value. (required)
  -h, --help[=true|false]                                                              help for remove-grant
      --project-id-list-grants-project-id-parameter-one-of string                      project-id-list-grants-project-id-parameter-one-of
      --project-id-string string                                                       project-id-string
      --request string                                                                 JSON payload for request body fields
```

### Options inherited from parent commands

```
      --config string        config file (default is $HOME/.config/equinix/equinix.yaml)
      --debug[=true|false]   Enable debug logging for HTTP requests
  -f, --format string        Format to use for output (json or yaml) (default "json")
```

### SEE ALSO

* [equinix access v1-access-policy](equinix_access_v1-access-policy.md)	 - Manage v1-access-policy resources

