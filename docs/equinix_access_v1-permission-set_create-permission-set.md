## equinix access v1-permission-set create-permission-set

Create Permission Set

### Synopsis

Allows users to define a permission set object which can then be used as a reusable building block when defining access policies.  The permission set is created in the project identified by the `projectId`. A permission set is conceptually a set of action/resource tuples. The set is computed based on the `permissions`, `intersect`, and `subtract` fields. Each of those fields is a unioned composite and are then combined by taking the `permissions` tuples, intersected with the `intersect` tuples, and then from that the `subtract` tuples are removed. Access to this operation is controlled by the project being accessed. The auth token's access policy must allow `action:use/createPermissionSet`.

Use --request flag to provide optional JSON payload fields.

```
equinix access v1-permission-set create-permission-set [flags]
```

### Options

```
      --create-permission-set-body-allow-bad-refs string      create-permission-set-body-allow-bad-refs
      --create-permission-set-body-description string         create-permission-set-body-description
      --create-permission-set-body-intersect intersect        Entries must appear in both the intersect field and the `permissions` to be in the                 results from this permission object. (JSON array)
      --create-permission-set-body-permission-set-id string   Uniquely identifies a PermissionSet within a project.
      --create-permission-set-body-permissions string         A set of permissions, each of which may be an inline permission, a permission set reference,   or a foreign access policy reference. (JSON array)
      --create-permission-set-body-subtract subtract          Entries in the subtract field are not included in the results from this permission                object. (JSON array)
      --create-permission-set-body-tags string                Additional user-controlled data about this resource. (JSON)
  -h, --help[=true|false]                                     help for create-permission-set
      --project-id string                                     Globally unique identifier of a project. Callers may URL encode this value. (required)
      --request string                                        JSON payload for additional optional fields not exposed as flags
```

### Options inherited from parent commands

```
      --config string        config file (default is $HOME/.config/equinix/equinix.yaml)
      --debug[=true|false]   Enable debug logging for HTTP requests
  -f, --format string        Format to use for output (json or yaml) (default "json")
```

### SEE ALSO

* [equinix access v1-permission-set](equinix_access_v1-permission-set.md)	 - Manage v1-permission-set resources

