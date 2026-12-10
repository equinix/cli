## equinix access v1-access-policy list-access-policies

List Access Policies

### Synopsis

Allows a user to page through all of the access policies within a project. The project is identified by `projectId`. Access to this operation is controlled by the project being accessed. The auth token's access policy must allow `action:use/listAccessPolicies`.

Use --request flag to provide optional JSON payload fields.

```
equinix access v1-access-policy list-access-policies [flags]
```

### Options

```
  -h, --help[=true|false]   help for list-access-policies
      --project-id string   Globally unique identifier of a project. Callers may URL encode this value. (required)
      --request string      JSON payload for request body fields
```

### Options inherited from parent commands

```
      --config string        config file (default is $HOME/.config/equinix/equinix.yaml)
      --debug[=true|false]   Enable debug logging for HTTP requests
  -f, --format string        Format to use for output (json or yaml) (default "json")
```

### SEE ALSO

* [equinix access v1-access-policy](equinix_access_v1-access-policy.md)	 - Manage v1-access-policy resources

