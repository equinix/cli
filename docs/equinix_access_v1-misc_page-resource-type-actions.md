## equinix access v1-misc page-resource-type-actions

Page Resource Type Actions

### Synopsis

Allows a user to page through the actions which can be invoked for a given `serviceId` and `resourceType`. This allows users to discover what actions apply to what resource types when defining access policies. Access to this is operation is controlled by the project specified by `projectId`. When the service mask that applies to the project does not allow any access to the service an exception is thrown. The auth token's access policy must allow `action:use/listResourceTypeActions`.

Use --request flag to provide optional JSON payload fields.

```
equinix access v1-misc page-resource-type-actions [flags]
```

### Options

```
  -h, --help[=true|false]                 help for page-resource-type-actions
      --last-action string                last-action field
      --page-size int                     page-size field
      --project-ern string                project-ern field
      --project-id string                 Globally unique identifier of a project. Callers may URL encode this value. (required)
      --request string                    JSON payload for additional optional fields not exposed as flags
      --resource-type string              resource-type field
      --resource-type-service-id string   resource-type-service-id field
      --service-id string                 service-id field
```

### Options inherited from parent commands

```
      --config string        config file (default is $HOME/.config/equinix/equinix.yaml)
      --debug[=true|false]   Enable debug logging for HTTP requests
  -f, --format string        Format to use for output (json or yaml) (default "json")
```

### SEE ALSO

* [equinix access v1-misc](equinix_access_v1-misc.md)	 - Manage v1-misc resources

