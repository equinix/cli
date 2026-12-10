## equinix access v1-access-policy disable-access-policy

Disable Access Policy

### Synopsis

Allows a user to disable an access policy identified by either the `accessPolicyId` or the `accessPolicyErn` parameter. The access policy is updated in the project identified by the `accessPolicyErn` if provided, else in the project that owns the access policy being used to invoke the operation. Disabling an access policy means that it is not available for users to assume via token exchange and current tokens with this access policy as their scope will eventually lose access. Access to this operation is controlled by the access policy being accessed. The auth token's access policy must allow `action:use/disableAccessPolicy`.

Use --request flag to provide optional JSON payload fields.

```
equinix access v1-access-policy disable-access-policy [flags]
```

### Options

```
      --access-policy-id-string string                              access-policy-id-string
  -h, --help[=true|false]                                           help for disable-access-policy
      --last-rev-body-last-rev string                               An opaque string that represents the expected revision of a given resource. This is provided when a resource is   updated so that if a concurrent update has occurred since the resource was read, then the collision will be detected.
      --project-id-list-grants-project-id-parameter-one-of string   project-id-list-grants-project-id-parameter-one-of
      --project-id-string string                                    project-id-string
      --request string                                              JSON payload for additional optional fields not exposed as flags
```

### Options inherited from parent commands

```
      --config string        config file (default is $HOME/.config/equinix/equinix.yaml)
      --debug[=true|false]   Enable debug logging for HTTP requests
  -f, --format string        Format to use for output (json or yaml) (default "json")
```

### SEE ALSO

* [equinix access v1-access-policy](equinix_access_v1-access-policy.md)	 - Manage v1-access-policy resources

