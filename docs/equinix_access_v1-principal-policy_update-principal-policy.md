## equinix access v1-principal-policy update-principal-policy

Update Principal Policy

### Synopsis

Updates a principal policy in a project by user principal. Access to this operation is controlled at the project level. Fails if the policy is disabled. The auth token's access policy must allow `action:use/updatePrincipalPolicy`.

Use --request flag to provide optional JSON payload fields.

```
equinix access v1-principal-policy update-principal-policy [flags]
```

### Options

```
  -h, --help[=true|false]                                    help for update-principal-policy
      --project-id string                                    Globally unique identifier of a project. Callers may URL encode this value. (required)
      --request string                                       JSON payload for additional optional fields not exposed as flags
      --update-principal-policy-body-allow-bad-refs string   update-principal-policy-body-allow-bad-refs
      --update-principal-policy-body-description string      update-principal-policy-body-description
      --update-principal-policy-body-last-rev string         An opaque string that represents the expected revision of a given resource. This is provided when a resource is   updated so that if a concurrent update has occurred since the resource was read, then the collision will be detected.
      --update-principal-policy-body-permissions string      update-principal-policy-body-permissions (JSON array)
      --update-principal-policy-body-tags string             Additional user-controlled data about this resource. (JSON)
      --user-principal string                                Globally unique string identifier for a principal formatted like \"principal:...\". Callers may URL encode this value. (required)
```

### Options inherited from parent commands

```
      --config string        config file (default is $HOME/.config/equinix/equinix.yaml)
      --debug[=true|false]   Enable debug logging for HTTP requests
  -f, --format string        Format to use for output (json or yaml) (default "json")
```

### SEE ALSO

* [equinix access v1-principal-policy](equinix_access_v1-principal-policy.md)	 - Manage v1-principal-policy resources

