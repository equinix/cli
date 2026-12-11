## equinix access v1-misc list-resource-types

List Resource Types

### Synopsis

Allows a user to page through the resource types defined for a given `serviceId`. This allows users to discover what resource types are available to be used when defining access policies. Access to this is operation is controlled by the project specified by `projectId`. When the service mask that applies to the project does not allow any access to the service an exception is thrown. The auth token's access policy must allow `action:use/listResourceTypes`.

Use --request flag to provide optional JSON payload fields.

```
equinix access v1-misc list-resource-types [flags]
```

### Options

```
  -h, --help[=true|false]    help for list-resource-types
      --page-size int        page-size field
      --page-token string    page-token field
      --project-ern string   project-ern field
      --project-id string    Globally unique identifier of a project. Callers may URL encode this value. (required)
      --request string       JSON payload for additional optional fields not exposed as flags
      --service-id string    service-id field
```

### Options inherited from parent commands

```
      --config string        config file (default is $HOME/.config/equinix/equinix.yaml)
      --debug[=true|false]   Enable debug logging for HTTP requests
  -f, --format string        Format to use for output (json or yaml) (default "json")
```

### SEE ALSO

* [equinix access v1-misc](equinix_access_v1-misc.md)	 - Manage v1-misc resources

