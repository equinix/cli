# equinix access v1-principal-policy

Manage v1-principal-policy resources

Commands for managing v1-principal-policy resources in the API

## Global options

```
      --config string        config file (default is $HOME/.config/equinix/equinix.yaml)
      --debug[=true|false]   Enable debug logging for HTTP requests
  -f, --format string        Format to use for output (json or yaml) (default "json")
```

## Commands

| Command | Description |
| --- | --- |
| [disable-principal-policy](#disable-principal-policy) | Disable Principal Policy |
| [enable-principal-policy](#enable-principal-policy) | Enable Principal Policy |
| [get-principal-policy](#get-principal-policy) | Get Principal Policy |
| [list-principal-policies](#list-principal-policies) | List Principal Policies |
| [update-principal-policy](#update-principal-policy) | Update Principal Policy |

## disable-principal-policy

Disable Principal Policy

Disables a principal policy in a project by user principal. Disabling a principal policy means it will not be available for use by the principal and will appear as if it does not exist via access-use APIs. Access to this operation is controlled at the project level. The auth token's access policy must allow `action:use/disablePrincipalPolicy`.

Use --request flag to provide optional JSON payload fields.

```
equinix access v1-principal-policy disable-principal-policy [flags]
```

**Options**

```
      --last-rev-body-last-rev string   An opaque string that represents the expected revision of a given resource. This is provided when a resource is   updated so that if a concurrent update has occurred since the resource was read, then the collision will be detected.
      --project-id string               Globally unique identifier of a project. Callers may URL encode this value. (required)
      --request string                  JSON payload for additional optional fields not exposed as flags
      --user-principal string           Globally unique string identifier for a principal formatted like \"principal:...\". Callers may URL encode this value. (required)
```

## enable-principal-policy

Enable Principal Policy

Enables a principal policy in a project by user principal. This reverses the effect of disabling a principal policy. Access to this operation is controlled at the project level. The auth token's access policy must allow `action:use/enablePrincipalPolicy`.

Use --request flag to provide optional JSON payload fields.

```
equinix access v1-principal-policy enable-principal-policy [flags]
```

**Options**

```
      --last-rev-body-last-rev string   An opaque string that represents the expected revision of a given resource. This is provided when a resource is   updated so that if a concurrent update has occurred since the resource was read, then the collision will be detected.
      --project-id string               Globally unique identifier of a project. Callers may URL encode this value. (required)
      --request string                  JSON payload for additional optional fields not exposed as flags
      --user-principal string           Globally unique string identifier for a principal formatted like \"principal:...\". Callers may URL encode this value. (required)
```

## get-principal-policy

Get Principal Policy

Retrieves a principal policy in a project by user principal. Access to this operation is controlled at the project level. Returns nil if the policy is disabled. The auth token's access policy must allow `action:use/getPrincipalPolicy`.

Use --request flag to provide optional JSON payload fields.

```
equinix access v1-principal-policy get-principal-policy [flags]
```

**Options**

```
      --project-id string       Globally unique identifier of a project. Callers may URL encode this value. (required)
      --request string          JSON payload for request body fields
      --user-principal string   Globally unique string identifier for a principal formatted like \"principal:...\". Callers may URL encode this value. (required)
```

## list-principal-policies

List Principal Policies

Allows an admin to list principal policies in a project with pagination. Access to this operation is controlled by the project. Includes disabled policies so admins can re-enable them. The auth token's access policy must allow `action:use/listPrincipalPolicies`.

Use --request flag to provide optional JSON payload fields.

```
equinix access v1-principal-policy list-principal-policies [flags]
```

**Options**

```
      --page-size int       page-size field
      --page-token string   page-token field
      --project-id string   Globally unique identifier of a project. Callers may URL encode this value. (required)
      --request string      JSON payload for additional optional fields not exposed as flags
```

## update-principal-policy

Update Principal Policy

Updates a principal policy in a project by user principal. Access to this operation is controlled at the project level. Fails if the policy is disabled. The auth token's access policy must allow `action:use/updatePrincipalPolicy`.

Use --request flag to provide optional JSON payload fields.

```
equinix access v1-principal-policy update-principal-policy [flags]
```

**Options**

```
      --project-id string                                    Globally unique identifier of a project. Callers may URL encode this value. (required)
      --request string                                       JSON payload for additional optional fields not exposed as flags
      --update-principal-policy-body-allow-bad-refs string   update-principal-policy-body-allow-bad-refs
      --update-principal-policy-body-description string      update-principal-policy-body-description
      --update-principal-policy-body-last-rev string         An opaque string that represents the expected revision of a given resource. This is provided when a resource is   updated so that if a concurrent update has occurred since the resource was read, then the collision will be detected.
      --update-principal-policy-body-permissions string      update-principal-policy-body-permissions (JSON array)
      --update-principal-policy-body-tags string             Additional user-controlled data about this resource. (JSON)
      --user-principal string                                Globally unique string identifier for a principal formatted like \"principal:...\". Callers may URL encode this value. (required)
```
