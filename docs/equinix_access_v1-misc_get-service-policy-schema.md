## equinix access v1-misc get-service-policy-schema

Get Service Policy Schema

### Synopsis

Allows a user to retrieve the Cedar schema for the given service, in JSON representation. The Cedar schema describes the attributes and resource types that can be referenced in access policy conditions for each action of the service. Access is controlled based on the project identified by `projectId`. The auth token's access policy must allow `action:use/getServicePolicySchema`.

Use --request flag to provide optional JSON payload fields.

```
equinix access v1-misc get-service-policy-schema [flags]
```

### Options

```
  -h, --help[=true|false]   help for get-service-policy-schema
      --project-id string   Globally unique identifier of a project. Callers may URL encode this value. (required)
      --request string      JSON payload for additional optional fields not exposed as flags
      --service-id string   service-id field
```

### Options inherited from parent commands

```
      --config string        config file (default is $HOME/.config/equinix/equinix.yaml)
      --debug[=true|false]   Enable debug logging for HTTP requests
  -f, --format string        Format to use for output (json or yaml) (default "json")
```

### SEE ALSO

* [equinix access v1-misc](equinix_access_v1-misc.md)	 - Manage v1-misc resources

