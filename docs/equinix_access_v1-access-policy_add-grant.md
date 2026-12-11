## equinix access v1-access-policy add-grant

Add Grant

### Synopsis

Allows a user to add an external grant to an access policy including a managed policy. Access to this operation is controlled by the access policy being accessed. The auth token's access policy must allow `action:use/addGrant`.

Use --request flag to provide optional JSON payload fields.

```
equinix access v1-access-policy add-grant [flags]
```

### Options

```
      --access-policy-id-list-grants-access-policy-id-parameter-one-of-string string   access-policy-id-list-grants-access-policy-id-parameter-one-of-string
      --access-policy-id-string string                                                 access-policy-id-string
      --add-grant-body-grantee-string string                                           add-grant-body-grantee-string
      --add-grant-body-last-rev string                                                 An opaque string that represents the expected revision of a given resource. This is provided when a resource is   updated so that if a concurrent update has occurred since the resource was read, then the collision will be detected.
  -h, --help[=true|false]                                                              help for add-grant
      --project-id-list-grants-project-id-parameter-one-of string                      project-id-list-grants-project-id-parameter-one-of
      --project-id-string string                                                       project-id-string
      --request string                                                                 JSON payload for additional optional fields not exposed as flags
```

### Options inherited from parent commands

```
      --config string        config file (default is $HOME/.config/equinix/equinix.yaml)
      --debug[=true|false]   Enable debug logging for HTTP requests
  -f, --format string        Format to use for output (json or yaml) (default "json")
```

### SEE ALSO

* [equinix access v1-access-policy](equinix_access_v1-access-policy.md)	 - Manage v1-access-policy resources

