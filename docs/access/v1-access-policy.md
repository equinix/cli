# equinix access v1-access-policy

Manage v1-access-policy resources

Commands for managing v1-access-policy resources in the API

## Global options

```
      --config string        config file (default is $HOME/.config/equinix/equinix.yaml)
      --debug[=true|false]   Enable debug logging for HTTP requests
  -f, --format string        Format to use for output (json or yaml) (default "json")
```

## Commands

| Command | Description |
| --- | --- |
| [add-grant](#add-grant) | Add Grant |
| [create-access-policy](#create-access-policy) | Create Access Policy |
| [delete-access-policy](#delete-access-policy) | Delete Access Policy |
| [disable-access-policy](#disable-access-policy) | Disable Access Policy |
| [enable-access-policy](#enable-access-policy) | Enable Access Policy |
| [get-access-policy](#get-access-policy) | Get Access Policy |
| [list-access-policies](#list-access-policies) | List Access Policies |
| [list-grants](#list-grants) | List Grants |
| [remove-grant](#remove-grant) | Remove Grant |
| [update-access-policy](#update-access-policy) | Update Access Policy |

## add-grant

Add Grant

Allows a user to add an external grant to an access policy including a managed policy. Access to this operation is controlled by the access policy being accessed. The auth token's access policy must allow `action:use/addGrant`.

Use --request flag to provide optional JSON payload fields.

```
equinix access v1-access-policy add-grant [flags]
```

**Options**

```
      --access-policy-id-list-grants-access-policy-id-parameter-one-of-string string   access-policy-id-list-grants-access-policy-id-parameter-one-of-string
      --access-policy-id-string string                                                 access-policy-id-string
      --add-grant-body-grantee-string string                                           add-grant-body-grantee-string
      --add-grant-body-last-rev string                                                 An opaque string that represents the expected revision of a given resource. This is provided when a resource is   updated so that if a concurrent update has occurred since the resource was read, then the collision will be detected.
      --project-id-list-grants-project-id-parameter-one-of string                      project-id-list-grants-project-id-parameter-one-of
      --project-id-string string                                                       project-id-string
      --request string                                                                 JSON payload for additional optional fields not exposed as flags
```

## create-access-policy

Create Access Policy

Allows a user to create a new access policy. The access policy is created in the project identified by the `projectId`. An access policy contains that same data as a permission set but also includes the `grants` field for indicating what principals can use the access policy. Access to this operation is controlled by the project being accessed. The auth token's access policy must allow `action:use/createAccessPolicy`.

Use --request flag to provide optional JSON payload fields.

```
equinix access v1-access-policy create-access-policy [flags]
```

**Options**

```
      --create-access-policy-body-access-policy-id string   Uniquely identifies an access policy within a project.
      --create-access-policy-body-allow-bad-refs string     create-access-policy-body-allow-bad-refs
      --create-access-policy-body-description string        create-access-policy-body-description
      --create-access-policy-body-intersect intersect       Entries must appear in both the intersect field and the `permissions` to be in the                 results from this permission object. (JSON array)
      --create-access-policy-body-permissions string        A set of permissions, each of which may be an inline permission, a permission set reference,   or a foreign access policy reference. (JSON array)
      --create-access-policy-body-subtract subtract         Entries in the subtract field are not included in the results from this permission                object. (JSON array)
      --create-access-policy-body-tags string               Additional user-controlled data about this resource. (JSON)
      --project-id string                                   Globally unique identifier of a project. Callers may URL encode this value. (required)
      --request string                                      JSON payload for additional optional fields not exposed as flags
```

## delete-access-policy

Delete Access Policy

Allows a user to delete an access policy identified by either the `accessPolicyId` or the `accessPolicyErn` parameter. The access policy is deleted from the project identified by the `accessPolicyErn` if provided, else in the project that owns the access policy being used to invoke the operation. The project must be disabled and not have any grants in order for it to be deleted. Access to this operation is controlled by the access policy being accessed. The auth token's access policy must allow `action:use/deleteAccessPolicy`.

Use --request flag to provide optional JSON payload fields.

```
equinix access v1-access-policy delete-access-policy [flags]
```

**Options**

```
      --access-policy-id-string string                              access-policy-id-string
      --last-rev-body-last-rev string                               An opaque string that represents the expected revision of a given resource. This is provided when a resource is   updated so that if a concurrent update has occurred since the resource was read, then the collision will be detected.
      --project-id-list-grants-project-id-parameter-one-of string   project-id-list-grants-project-id-parameter-one-of
      --project-id-string string                                    project-id-string
      --request string                                              JSON payload for additional optional fields not exposed as flags
```

## disable-access-policy

Disable Access Policy

Allows a user to disable an access policy identified by either the `accessPolicyId` or the `accessPolicyErn` parameter. The access policy is updated in the project identified by the `accessPolicyErn` if provided, else in the project that owns the access policy being used to invoke the operation. Disabling an access policy means that it is not available for users to assume via token exchange and current tokens with this access policy as their scope will eventually lose access. Access to this operation is controlled by the access policy being accessed. The auth token's access policy must allow `action:use/disableAccessPolicy`.

Use --request flag to provide optional JSON payload fields.

```
equinix access v1-access-policy disable-access-policy [flags]
```

**Options**

```
      --access-policy-id-string string                              access-policy-id-string
      --last-rev-body-last-rev string                               An opaque string that represents the expected revision of a given resource. This is provided when a resource is   updated so that if a concurrent update has occurred since the resource was read, then the collision will be detected.
      --project-id-list-grants-project-id-parameter-one-of string   project-id-list-grants-project-id-parameter-one-of
      --project-id-string string                                    project-id-string
      --request string                                              JSON payload for additional optional fields not exposed as flags
```

## enable-access-policy

Enable Access Policy

Allows a user to enable an access policy identified by either the `accessPolicyId` or the `accessPolicyErn` parameter. The access policy is updated in the project identified by the `accessPolicyErn` if provided, else in the project that owns the access policy being used to invoke the operation. This reverses the effect of disabling an access policy. Access to this operation is controlled by the access policy being accessed. The auth token's access policy must allow `action:use/enableAccessPolicy`.

Use --request flag to provide optional JSON payload fields.

```
equinix access v1-access-policy enable-access-policy [flags]
```

**Options**

```
      --access-policy-id-string string                              access-policy-id-string
      --last-rev-body-last-rev string                               An opaque string that represents the expected revision of a given resource. This is provided when a resource is   updated so that if a concurrent update has occurred since the resource was read, then the collision will be detected.
      --project-id-list-grants-project-id-parameter-one-of string   project-id-list-grants-project-id-parameter-one-of
      --project-id-string string                                    project-id-string
      --request string                                              JSON payload for additional optional fields not exposed as flags
```

## get-access-policy

Get Access Policy

Allows a user to retrieve the definition of an access policy identified by `accessPolicyId`. The access policy is retrieved from the project identified by `projectId`. Access to this operation is controlled by the access policy being accessed. The auth token's access policy must allow `action:use/getAccessPolicy`.

Use --request flag to provide optional JSON payload fields.

```
equinix access v1-access-policy get-access-policy [flags]
```

**Options**

```
      --access-policy-id-list-grants-access-policy-id-parameter-one-of-string string   access-policy-id-list-grants-access-policy-id-parameter-one-of-string
      --access-policy-id-string string                                                 access-policy-id-string
      --project-id-list-grants-project-id-parameter-one-of string                      project-id-list-grants-project-id-parameter-one-of
      --project-id-string string                                                       project-id-string
      --request string                                                                 JSON payload for request body fields
```

## list-access-policies

List Access Policies

Allows a user to page through all of the access policies within a project. The project is identified by `projectId`. Access to this operation is controlled by the project being accessed. The auth token's access policy must allow `action:use/listAccessPolicies`.

Use --request flag to provide optional JSON payload fields.

```
equinix access v1-access-policy list-access-policies [flags]
```

**Options**

```
      --project-id string   Globally unique identifier of a project. Callers may URL encode this value. (required)
      --request string      JSON payload for request body fields
```

## list-grants

List Grants

Allows a user to page through the external grants of an access policy including a managed policy. Access to this operation is controlled by the access policy being accessed. The auth token's access policy must allow `action:use/listGrants`.

Use --request flag to provide optional JSON payload fields.

```
equinix access v1-access-policy list-grants [flags]
```

**Options**

```
      --access-policy-id-list-grants-access-policy-id-parameter-one-of-string string   access-policy-id-list-grants-access-policy-id-parameter-one-of-string
      --access-policy-id-string string                                                 access-policy-id-string
      --page-size int                                                                  page-size field
      --page-token string                                                              page-token field
      --project-id-list-grants-project-id-parameter-one-of string                      project-id-list-grants-project-id-parameter-one-of
      --project-id-string string                                                       project-id-string
      --request string                                                                 JSON payload for additional optional fields not exposed as flags
```

## remove-grant

Remove Grant

Allows a user to remove an external grant from an access policy including a managed policy. Access to this operation is controlled by the access policy being accessed. The auth token's access policy must allow `action:use/removeGrant`.

Use --request flag to provide optional JSON payload fields.

```
equinix access v1-access-policy remove-grant [flags]
```

**Options**

```
      --access-policy-id-list-grants-access-policy-id-parameter-one-of-string string   access-policy-id-list-grants-access-policy-id-parameter-one-of-string
      --access-policy-id-string string                                                 access-policy-id-string
      --grant-id string                                                                Uniquely identifies an access policy grant. Callers may URL encode this value. (required)
      --project-id-list-grants-project-id-parameter-one-of string                      project-id-list-grants-project-id-parameter-one-of
      --project-id-string string                                                       project-id-string
      --request string                                                                 JSON payload for request body fields
```

## update-access-policy

Update Access Policy

Allows a user to update the definition of an access policy identified by the `accessPolicyId`. The access policy is updated in the project identified by the `projectId`. It is possible that some of the objects referenced by the updated access policy no longer exist or are no longer accessible. Such cases will produce an error unless the `allowBadRefs` parameter is set to "existing". Setting this parameter allows users to update access policies even if something unrelated to their update has changed since the access policy was created. Using this flag allows urgent access policy changes to be made without requiring the caller to address issues outside of their immediate concrent. Access to this operation is controlled by the access policy being accessed. The auth token's access policy must allow `action:use/updateAccessPolicy`.

Use --request flag to provide optional JSON payload fields.

```
equinix access v1-access-policy update-access-policy [flags]
```

**Options**

```
      --access-policy-id-string string                              access-policy-id-string
      --project-id-list-grants-project-id-parameter-one-of string   project-id-list-grants-project-id-parameter-one-of
      --project-id-string string                                    project-id-string
      --request string                                              JSON payload for additional optional fields not exposed as flags
      --update-access-policy-body-allow-bad-refs string             update-access-policy-body-allow-bad-refs
      --update-access-policy-body-description string                update-access-policy-body-description
      --update-access-policy-body-intersect intersect               Entries must appear in both the intersect field and the `permissions` to be in the                 results from this permission object. (JSON array)
      --update-access-policy-body-last-rev string                   An opaque string that represents the expected revision of a given resource. This is provided when a resource is   updated so that if a concurrent update has occurred since the resource was read, then the collision will be detected.
      --update-access-policy-body-permissions string                A set of permissions, each of which may be an inline permission, a permission set reference,   or a foreign access policy reference. (JSON array)
      --update-access-policy-body-subtract subtract                 Entries in the subtract field are not included in the results from this permission                object. (JSON array)
      --update-access-policy-body-tags string                       Additional user-controlled data about this resource. (JSON)
```
