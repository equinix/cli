# equinix access v1-role

Manage v1-role resources

Commands for managing v1-role resources in the API

## Global options

```
      --config string        config file (default is $HOME/.config/equinix/equinix.yaml)
      --debug[=true|false]   Enable debug logging for HTTP requests
  -f, --format string        Format to use for output (json or yaml) (default "json")
```

## Commands

| Command | Description |
| --- | --- |
| [list-roles](#list-roles) | List Roles |
| [list-roles-by-project-id](#list-roles-by-project-id) | list roles useable by project |

## list-roles

List Roles

Get a page of all the Roles visible. All System and Product roles are visibile, but visibility of Custom Roles depend on the claims in the token. For an Access Policy token, all Custom Roles usable by the project are visible (if given, otherwise the project that owns the Access Policy). For a Role Assignment token, all Custom Roles usable by the token's Organization are visible and the project args are unsupported. The auth token's access policy must allow `action:use/listRoles`.

Use --request flag to provide optional JSON payload fields.

```
equinix access v1-role list-roles [flags]
```

**Options**

```
      --page-size int        page-size field
      --page-token string    page-token field
      --project-ern string   project-ern field
      --project-id string    project-id field
      --request string       JSON payload for additional optional fields not exposed as flags
```

## list-roles-by-project-id

list roles useable by project

Get a page of all the Roles visible. All System and Product roles are visibile, but visibility of Custom Roles depend on the claims in the token. For an Access Policy token, all Custom Roles usable by the project are visible (if given, otherwise the project that owns the Access Policy). For a Role Assignment token, all Custom Roles usable by the token's Organization are visible and the project args are unsupported. The auth token's access policy must allow `action:use/listRoles`.

Use --request flag to provide optional JSON payload fields.

```
equinix access v1-role list-roles-by-project-id [flags]
```

**Options**

```
      --page-size int        page-size field
      --page-token string    page-token field
      --project-ern string   project-ern field
      --project-id string    Globally unique identifier of a project. Callers may URL encode this value. (required)
      --request string       JSON payload for additional optional fields not exposed as flags
```
