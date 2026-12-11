## equinix access v1-access-policy get-access-policy

Get Access Policy

### Synopsis

Allows a user to retrieve the definition of an access policy identified by `accessPolicyId`. The access policy is retrieved from the project identified by `projectId`. Access to this operation is controlled by the access policy being accessed. The auth token's access policy must allow `action:use/getAccessPolicy`.

Use --request flag to provide optional JSON payload fields.

```
equinix access v1-access-policy get-access-policy [flags]
```

### Options

```
      --access-policy-id-list-grants-access-policy-id-parameter-one-of-string string   access-policy-id-list-grants-access-policy-id-parameter-one-of-string
      --access-policy-id-string string                                                 access-policy-id-string
  -h, --help[=true|false]                                                              help for get-access-policy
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

