# equinix access v1-permission-set

Manage v1-permission-set resources

Commands for managing v1-permission-set resources in the API

## Global options

```
      --config string        config file (default is $HOME/.config/equinix/equinix.yaml)
      --debug[=true|false]   Enable debug logging for HTTP requests
  -f, --format string        Format to use for output (json or yaml) (default "json")
```

## Commands

| Command | Description |
| --- | --- |
| [create-permission-set](#create-permission-set) | Create Permission Set |
| [delete-permission-set](#delete-permission-set) | Delete Permission Set |
| [get-permission-set](#get-permission-set) | Get Permission Set |
| [list-permission-sets](#list-permission-sets) | List Permission Sets |
| [update-permission-set](#update-permission-set) | Update Permission Set |

## create-permission-set

Create Permission Set

Allows users to define a permission set object which can then be used as a reusable building block when defining access policies.  The permission set is created in the project identified by the `projectId`. A permission set is conceptually a set of action/resource tuples. The set is computed based on the `permissions`, `intersect`, and `subtract` fields. Each of those fields is a unioned composite and are then combined by taking the `permissions` tuples, intersected with the `intersect` tuples, and then from that the `subtract` tuples are removed. Access to this operation is controlled by the project being accessed. The auth token's access policy must allow `action:use/createPermissionSet`.

Use --request flag to provide optional JSON payload fields.

```
equinix access v1-permission-set create-permission-set [flags]
```

**Options**

```
      --create-permission-set-body-allow-bad-refs string      create-permission-set-body-allow-bad-refs
      --create-permission-set-body-description string         create-permission-set-body-description
      --create-permission-set-body-intersect intersect        Entries must appear in both the intersect field and the `permissions` to be in the                 results from this permission object. (JSON array)
      --create-permission-set-body-permission-set-id string   Uniquely identifies a PermissionSet within a project.
      --create-permission-set-body-permissions string         A set of permissions, each of which may be an inline permission, a permission set reference,   or a foreign access policy reference. (JSON array)
      --create-permission-set-body-subtract subtract          Entries in the subtract field are not included in the results from this permission                object. (JSON array)
      --create-permission-set-body-tags string                Additional user-controlled data about this resource. (JSON)
      --project-id string                                     Globally unique identifier of a project. Callers may URL encode this value. (required)
      --request string                                        JSON payload for additional optional fields not exposed as flags
```

## delete-permission-set

Delete Permission Set

Allows a user to delete a permission set identified by either the `permissionSetId` or the `permissionSetErn` parameter. The permission set must not be referenced by any other permission sets or access policies in order for it to be deleted. Access to this operation is controlled by the permission set being accessed. The auth token's access policy must allow `action:use/deletePermissionSet`.

Use --request flag to provide optional JSON payload fields.

```
equinix access v1-permission-set delete-permission-set [flags]
```

**Options**

```
      --last-rev-body-last-rev string                               An opaque string that represents the expected revision of a given resource. This is provided when a resource is   updated so that if a concurrent update has occurred since the resource was read, then the collision will be detected.
      --permission-set-id-string string                             permission-set-id-string
      --project-id-list-grants-project-id-parameter-one-of string   project-id-list-grants-project-id-parameter-one-of
      --project-id-string string                                    project-id-string
      --request string                                              JSON payload for additional optional fields not exposed as flags
```

## get-permission-set

Get Permission Set

Allows a user to retrieve the definition of a permission set identified by `permissionSetId`. The permission set is retrieved from the project identified by `projectId`. Access to this operation is controlled by the permission set being accessed. The auth token's access policy must allow `action:use/getPermissionSet`.

Use --request flag to provide optional JSON payload fields.

```
equinix access v1-permission-set get-permission-set [flags]
```

**Options**

```
      --permission-set-id-get-permission-set-permission-set-id-parameter-one-of-string string   permission-set-id-get-permission-set-permission-set-id-parameter-one-of-string
      --permission-set-id-string string                                                         permission-set-id-string
      --project-id-list-grants-project-id-parameter-one-of string                               project-id-list-grants-project-id-parameter-one-of
      --project-id-string string                                                                project-id-string
      --request string                                                                          JSON payload for request body fields
```

## list-permission-sets

List Permission Sets

Allows a user to page through all of the permission sets within a project. The project is identifed by the `projectId`. Access to this operation is controlled by the project being accessed. The auth token's access policy must allow `action:use/listPermissionSets`.

Use --request flag to provide optional JSON payload fields.

```
equinix access v1-permission-set list-permission-sets [flags]
```

**Options**

```
      --project-id string   Globally unique identifier of a project. Callers may URL encode this value. (required)
      --request string      JSON payload for request body fields
```

## update-permission-set

Update Permission Set

Allows a user to update the definition of a permission set identified by the `permissionSetId`. The permission set is updated in the project identified by `projectId`. It is possible that some of the objects referenced by the updated permission set no longer exist or are no longer accessible. Such cases will produce an error unless the `allowBadRefs` parameter is set to "existing". Setting this parameter allows users to update permission sets even if something unrelated to their update has changed since the permission set was created. Using this flag allows urgent permission set changes to be made without requiring the caller to address issues outside of their immediate concrent. Access to this operation is controlled by the permission set being accessed. The auth token's access policy must allow `action:use/updatePermissionSet`.

Use --request flag to provide optional JSON payload fields.

```
equinix access v1-permission-set update-permission-set [flags]
```

**Options**

```
      --permission-set-id-string string                             permission-set-id-string
      --project-id-list-grants-project-id-parameter-one-of string   project-id-list-grants-project-id-parameter-one-of
      --project-id-string string                                    project-id-string
      --request string                                              JSON payload for additional optional fields not exposed as flags
      --update-permission-set-body-allow-bad-refs string            update-permission-set-body-allow-bad-refs
      --update-permission-set-body-description string               update-permission-set-body-description
      --update-permission-set-body-intersect intersect              Entries must appear in both the intersect field and the `permissions` to be in the                 results from this permission object. (JSON array)
      --update-permission-set-body-last-rev string                  An opaque string that represents the expected revision of a given resource. This is provided when a resource is   updated so that if a concurrent update has occurred since the resource was read, then the collision will be detected.
      --update-permission-set-body-permissions string               A set of permissions, each of which may be an inline permission, a permission set reference,   or a foreign access policy reference. (JSON array)
      --update-permission-set-body-subtract subtract                Entries in the subtract field are not included in the results from this permission                object. (JSON array)
      --update-permission-set-body-tags string                      Additional user-controlled data about this resource. (JSON)
```
