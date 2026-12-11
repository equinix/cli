## equinix access v1-access-policy create-access-policy

Create Access Policy

### Synopsis

Allows a user to create a new access policy. The access policy is created in the project identified by the `projectId`. An access policy contains that same data as a permission set but also includes the `grants` field for indicating what principals can use the access policy. Access to this operation is controlled by the project being accessed. The auth token's access policy must allow `action:use/createAccessPolicy`.

Use --request flag to provide optional JSON payload fields.

```
equinix access v1-access-policy create-access-policy [flags]
```

### Options

```
      --create-access-policy-body-access-policy-id string   Uniquely identifies an access policy within a project.
      --create-access-policy-body-allow-bad-refs string     create-access-policy-body-allow-bad-refs
      --create-access-policy-body-description string        create-access-policy-body-description
      --create-access-policy-body-intersect intersect       Entries must appear in both the intersect field and the `permissions` to be in the                 results from this permission object. (JSON array)
      --create-access-policy-body-permissions string        A set of permissions, each of which may be an inline permission, a permission set reference,   or a foreign access policy reference. (JSON array)
      --create-access-policy-body-subtract subtract         Entries in the subtract field are not included in the results from this permission                object. (JSON array)
      --create-access-policy-body-tags string               Additional user-controlled data about this resource. (JSON)
  -h, --help[=true|false]                                   help for create-access-policy
      --project-id string                                   Globally unique identifier of a project. Callers may URL encode this value. (required)
      --request string                                      JSON payload for additional optional fields not exposed as flags
```

### Options inherited from parent commands

```
      --config string        config file (default is $HOME/.config/equinix/equinix.yaml)
      --debug[=true|false]   Enable debug logging for HTTP requests
  -f, --format string        Format to use for output (json or yaml) (default "json")
```

### SEE ALSO

* [equinix access v1-access-policy](equinix_access_v1-access-policy.md)	 - Manage v1-access-policy resources

