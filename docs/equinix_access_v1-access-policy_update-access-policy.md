## equinix access v1-access-policy update-access-policy

Update Access Policy

### Synopsis

Allows a user to update the definition of an access policy identified by the `accessPolicyId`. The access policy is updated in the project identified by the `projectId`. It is possible that some of the objects referenced by the updated access policy no longer exist or are no longer accessible. Such cases will produce an error unless the `allowBadRefs` parameter is set to "existing". Setting this parameter allows users to update access policies even if something unrelated to their update has changed since the access policy was created. Using this flag allows urgent access policy changes to be made without requiring the caller to address issues outside of their immediate concrent. Access to this operation is controlled by the access policy being accessed. The auth token's access policy must allow `action:use/updateAccessPolicy`.

Use --request flag to provide optional JSON payload fields.

```
equinix access v1-access-policy update-access-policy [flags]
```

### Options

```
      --access-policy-id-string string                              access-policy-id-string
  -h, --help[=true|false]                                           help for update-access-policy
      --project-id-list-grants-project-id-parameter-one-of string   project-id-list-grants-project-id-parameter-one-of
      --project-id-string string                                    project-id-string
      --request string                                              JSON payload for additional optional fields not exposed as flags
      --update-access-policy-body-allow-bad-refs string             update-access-policy-body-allow-bad-refs
      --update-access-policy-body-description string                update-access-policy-body-description
      --update-access-policy-body-intersect intersect               Entries must appear in both the intersect field and the `permissions` to be in the                 results from this permission object. (JSON array)
      --update-access-policy-body-last-rev string                   An opaque string that represents the expected revision of a given resource. This is provided when a resource is   updated so that if a concurrent update has occurred since the resource was read, then the collision will be detected.
      --update-access-policy-body-permissions string                A set of permissions, each of which may be an inline permission, a permission set reference,   or a foreign access policy reference. (JSON array)
      --update-access-policy-body-subtract subtract                 Entries in the subtract field are not included in the results from this permission                object. (JSON array)
      --update-access-policy-body-tags string                       Additional user-controlled data about this resource. (JSON)
```

### Options inherited from parent commands

```
      --config string        config file (default is $HOME/.config/equinix/equinix.yaml)
      --debug[=true|false]   Enable debug logging for HTTP requests
  -f, --format string        Format to use for output (json or yaml) (default "json")
```

### SEE ALSO

* [equinix access v1-access-policy](equinix_access_v1-access-policy.md)	 - Manage v1-access-policy resources

