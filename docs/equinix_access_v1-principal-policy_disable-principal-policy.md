## equinix access v1-principal-policy disable-principal-policy

Disable Principal Policy

### Synopsis

Disables a principal policy in a project by user principal. Disabling a principal policy means it will not be available for use by the principal and will appear as if it does not exist via access-use APIs. Access to this operation is controlled at the project level. The auth token's access policy must allow `action:use/disablePrincipalPolicy`.

Use --request flag to provide optional JSON payload fields.

```
equinix access v1-principal-policy disable-principal-policy [flags]
```

### Options

```
  -h, --help[=true|false]               help for disable-principal-policy
      --last-rev-body-last-rev string   An opaque string that represents the expected revision of a given resource. This is provided when a resource is   updated so that if a concurrent update has occurred since the resource was read, then the collision will be detected.
      --project-id string               Globally unique identifier of a project. Callers may URL encode this value. (required)
      --request string                  JSON payload for additional optional fields not exposed as flags
      --user-principal string           Globally unique string identifier for a principal formatted like \"principal:...\". Callers may URL encode this value. (required)
```

### Options inherited from parent commands

```
      --config string        config file (default is $HOME/.config/equinix/equinix.yaml)
      --debug[=true|false]   Enable debug logging for HTTP requests
  -f, --format string        Format to use for output (json or yaml) (default "json")
```

### SEE ALSO

* [equinix access v1-principal-policy](equinix_access_v1-principal-policy.md)	 - Manage v1-principal-policy resources

