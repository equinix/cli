# equinix access v1-role-assignment

Manage v1-role-assignment resources

Commands for managing v1-role-assignment resources in the API

## Global options

```
      --config string        config file (default is $HOME/.config/equinix/equinix.yaml)
      --debug[=true|false]   Enable debug logging for HTTP requests
  -f, --format string        Format to use for output (json or yaml) (default "json")
```

## Commands

| Command | Description |
| --- | --- |
| [create-role-assignment](#create-role-assignment) | Create Role Assignment |
| [delete-role-assignment](#delete-role-assignment) | Delete Role Assignment |
| [get-role-assignment](#get-role-assignment) | Get Role Assignment |
| [list-role-assignments](#list-role-assignments) | List Role Assignments |

## create-role-assignment

Create Role Assignment

Create a new RoleAssignment, thereby granting the principal the permissions defined by the given Role. The auth token's access policy must allow `action:use/createRoleAssignment`.

Use --request flag to provide optional JSON payload fields.

```
equinix access v1-role-assignment create-role-assignment [flags]
```

**Options**

```
      --create-role-assignment-input-additional-properties string     create-role-assignment-input-additional-properties (JSON)
      --create-role-assignment-input-assignment-scope-id string       create-role-assignment-input-assignment-scope-id
      --create-role-assignment-input-assignment-scope-parent string   create-role-assignment-input-assignment-scope-parent (JSON)
      --create-role-assignment-input-assignment-scope-type string     Type of object refered to by assignmentScope id; must be one of the types allowed by the Role
      --create-role-assignment-input-principal string                 The principal to be assigned to a Role.
      --create-role-assignment-input-role-id string                   Id of the Role to be assigned to the principal.
      --request string                                                JSON payload for additional optional fields not exposed as flags
```

## delete-role-assignment

Delete Role Assignment

Delete an existing RoleAssignment, thereby removing the permissions granted to the principal by the given Role. The auth token's access policy must allow `action:use/deleteRoleAssignment`.

Use --request flag to provide optional JSON payload fields.

```
equinix access v1-role-assignment delete-role-assignment [flags]
```

**Options**

```
      --request string              JSON payload for request body fields
      --role-assignment-id string   Uniquely identifies an access policy within a project. Callers may URL encode this value. (required)
```

## get-role-assignment

Get Role Assignment

Get a RoleAssignment by its id. For an Access Policy token, the RoleAssignment's assignmentScope must be at or below the project (if given, otherwise the project that owns the Access Policy) For a Role Assignment token, the RoleAssignment must be visible by the user and the project args are unsupported. The auth token's access policy must allow `action:use/getRoleAssignment`.

Use --request flag to provide optional JSON payload fields.

```
equinix access v1-role-assignment get-role-assignment [flags]
```

**Options**

```
      --request string              JSON payload for request body fields
      --role-assignment-id string   Uniquely identifies an access policy within a project. Callers may URL encode this value. (required)
```

## list-role-assignments

List Role Assignments

Get a page of all the RoleAssignments for the given assignment scope. The auth token's access policy must allow `action:use/listRoleAssignments`.

Use --request flag to provide optional JSON payload fields.

```
equinix access v1-role-assignment list-role-assignments [flags]
```

**Options**

```
      --assignment-scope-id string     assignment-scope-id field
      --assignment-scope-type string   assignment-scope-type field
      --page-size int                  page-size field
      --page-token string              page-token field
      --request string                 JSON payload for additional optional fields not exposed as flags
```
