## equinix access v1-role-assignment create-role-assignment

Create Role Assignment

### Synopsis

Create a new RoleAssignment, thereby granting the principal the permissions defined by the given Role. The auth token's access policy must allow `action:use/createRoleAssignment`.

Use --request flag to provide optional JSON payload fields.

```
equinix access v1-role-assignment create-role-assignment [flags]
```

### Options

```
      --create-role-assignment-input-additional-properties string     create-role-assignment-input-additional-properties (JSON)
      --create-role-assignment-input-assignment-scope-id string       create-role-assignment-input-assignment-scope-id
      --create-role-assignment-input-assignment-scope-parent string   create-role-assignment-input-assignment-scope-parent (JSON)
      --create-role-assignment-input-assignment-scope-type string     Type of object that defines the scope of a role assignment (e.g. PROJECT, ORGANIZATION).
      --create-role-assignment-input-principal string                 Globally unique string identifier for a principal formatted like \"principal:...\".
      --create-role-assignment-input-role-id string                   Uniquely identifies an access policy within a project.
  -h, --help[=true|false]                                             help for create-role-assignment
      --request string                                                JSON payload for additional optional fields not exposed as flags
```

### Options inherited from parent commands

```
      --config string        config file (default is $HOME/.config/equinix/equinix.yaml)
      --debug[=true|false]   Enable debug logging for HTTP requests
  -f, --format string        Format to use for output (json or yaml) (default "json")
```

### SEE ALSO

* [equinix access v1-role-assignment](equinix_access_v1-role-assignment.md)	 - Manage v1-role-assignment resources

