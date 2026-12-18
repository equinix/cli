# equinix access v1-misc

Manage v1-misc resources

Commands for managing v1-misc resources in the API

## Global options

```
      --config string        config file (default is $HOME/.config/equinix/equinix.yaml)
      --debug[=true|false]   Enable debug logging for HTTP requests
  -f, --format string        Format to use for output (json or yaml) (default "json")
```

## Commands

| Command | Description |
| --- | --- |
| [get-effective-permissions](#get-effective-permissions) | Get Effective Permissions |
| [get-service-policy-schema](#get-service-policy-schema) | Get Service Policy Schema |
| [list-action-sets](#list-action-sets) | List Action Sets |
| [list-actions](#list-actions) | List Actions |
| [list-resource-types](#list-resource-types) | List Resource Types |
| [page-resource-type-actions](#page-resource-type-actions) | Page Resource Type Actions |

## get-effective-permissions

Get Effective Permissions

Returns a unified representation of the caller's permissions for a given service, based on the supplied access token. A user in possession of a valid access token is always authorized to perform this operation. There is no corresponding action id, because permission to perform the operation does not depend on the role assignments or access policy of the caller. Permissions are always returned in the context of a specific project. When a project id is not supplied, permissions are returned for the project containing access policy in the access token's scope. When the access token is not associated with an access policy, a project id must be specified. The auth token's access policy must allow `action:use/getEffectivePermissions`.

Use --request flag to provide optional JSON payload fields.

```
equinix access v1-misc get-effective-permissions [flags]
```

**Options**

```
      --project-ern string   project-ern field
      --project-id string    Globally unique identifier of a project. Callers may URL encode this value. (required)
      --request string       JSON payload for additional optional fields not exposed as flags
      --service-id string    service-id field
```

## get-service-policy-schema

Get Service Policy Schema

Allows a user to retrieve the Cedar schema for the given service, in JSON representation. The Cedar schema describes the attributes and resource types that can be referenced in access policy conditions for each action of the service. Access is controlled based on the project identified by `projectId`. The auth token's access policy must allow `action:use/getServicePolicySchema`.

Use --request flag to provide optional JSON payload fields.

```
equinix access v1-misc get-service-policy-schema [flags]
```

**Options**

```
      --project-id string   Globally unique identifier of a project. Callers may URL encode this value. (required)
      --request string      JSON payload for additional optional fields not exposed as flags
      --service-id string   service-id field
```

## list-action-sets

List Action Sets

Allows a user to page through the action sets defined for a given `serviceId`. This allows users to discover what action sets are available to be used when defining access policies. Access to this is operation is controlled by the project specified by `projectId`.  The results are filtered according to the service mask of that same project. The auth token's access policy must allow `action:use/listActionSets`.

Use --request flag to provide optional JSON payload fields.

```
equinix access v1-misc list-action-sets [flags]
```

**Options**

```
      --page-size int        page-size field
      --page-token string    page-token field
      --project-ern string   project-ern field
      --project-id string    Globally unique identifier of a project. Callers may URL encode this value. (required)
      --request string       JSON payload for additional optional fields not exposed as flags
      --service-id string    service-id field
```

## list-actions

List Actions

Allows a user to page through the actions defined for a given `serviceId`. This allows users to discover what actions are available to be used when defining access policies.  Access to this is operation is controlled by the project specified by `projectId`.  The results are filtered according to the service mask of that same project. The results will include actions from all of the aspects which are accessible based on the service mask. When the service mask does not allow any access to the service an exception is thrown. The auth token's access policy must allow `action:use/listActions`.

Use --request flag to provide optional JSON payload fields.

```
equinix access v1-misc list-actions [flags]
```

**Options**

```
      --page-size int        page-size field
      --page-token string    page-token field
      --project-ern string   project-ern field
      --project-id string    Globally unique identifier of a project. Callers may URL encode this value. (required)
      --request string       JSON payload for additional optional fields not exposed as flags
      --service-id string    service-id field
```

## list-resource-types

List Resource Types

Allows a user to page through the resource types defined for a given `serviceId`. This allows users to discover what resource types are available to be used when defining access policies. Access to this is operation is controlled by the project specified by `projectId`. When the service mask that applies to the project does not allow any access to the service an exception is thrown. The auth token's access policy must allow `action:use/listResourceTypes`.

Use --request flag to provide optional JSON payload fields.

```
equinix access v1-misc list-resource-types [flags]
```

**Options**

```
      --page-size int        page-size field
      --page-token string    page-token field
      --project-ern string   project-ern field
      --project-id string    Globally unique identifier of a project. Callers may URL encode this value. (required)
      --request string       JSON payload for additional optional fields not exposed as flags
      --service-id string    service-id field
```

## page-resource-type-actions

Page Resource Type Actions

Allows a user to page through the actions which can be invoked for a given `serviceId` and `resourceType`. This allows users to discover what actions apply to what resource types when defining access policies. Access to this is operation is controlled by the project specified by `projectId`. When the service mask that applies to the project does not allow any access to the service an exception is thrown. The auth token's access policy must allow `action:use/listResourceTypeActions`.

Use --request flag to provide optional JSON payload fields.

```
equinix access v1-misc page-resource-type-actions [flags]
```

**Options**

```
      --last-action string                last-action field
      --page-size int                     page-size field
      --project-ern string                project-ern field
      --project-id string                 Globally unique identifier of a project. Callers may URL encode this value. (required)
      --request string                    JSON payload for additional optional fields not exposed as flags
      --resource-type string              resource-type field
      --resource-type-service-id string   resource-type-service-id field
      --service-id string                 service-id field
```
