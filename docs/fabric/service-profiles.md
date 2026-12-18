# equinix fabric service-profiles

Manage service-profiles resources

Commands for managing service-profiles resources in the API

## Global options

```
      --config string        config file (default is $HOME/.config/equinix/equinix.yaml)
      --debug[=true|false]   Enable debug logging for HTTP requests
  -f, --format string        Format to use for output (json or yaml) (default "json")
```

## Commands

| Command | Description |
| --- | --- |
| [create-service-profile](#create-service-profile) | Create Service Profile |
| [create-service-profile-action](#create-service-profile-action) | Create Service Profile Action |
| [delete-service-profile-by-uuid](#delete-service-profile-by-uuid) | Delete Service Profile |
| [get-service-profile-by-uuid](#get-service-profile-by-uuid) | Get Service Profile |
| [get-service-profile-environments-by-uuid](#get-service-profile-environments-by-uuid) | Get Service Profile Environments |
| [get-service-profile-metros-by-uuid](#get-service-profile-metros-by-uuid) | Get Service Profile Metros |
| [list-service-profiles](#list-service-profiles) | List Service Profiles |
| [put-service-profile-by-uuid](#put-service-profile-by-uuid) | Replace Service Profile |
| [search-service-profiles](#search-service-profiles) | Search Service Profiles |
| [service-profile-environment-action](#service-profile-environment-action) | Create Service Profile Environment Action |
| [update-service-profile-by-uuid](#update-service-profile-by-uuid) | Update Service Profile |

## create-service-profile

Create Service Profile

Create Service Profile creates Equinix Fabric™ Service Profile

Use --request flag to provide optional JSON payload fields.

```
equinix fabric service-profiles create-service-profile [flags]
```

**Options**

```
      --request string                                                          JSON payload for additional optional fields not exposed as flags
      --service-profile-request-access-point-type-configs string                service-profile-request-access-point-type-configs (JSON array)
      --service-profile-request-additional-properties string                    service-profile-request-additional-properties (JSON)
      --service-profile-request-allowed-emails string                           service-profile-request-allowed-emails (JSON array)
      --service-profile-request-custom-fields string                            service-profile-request-custom-fields (JSON array)
      --service-profile-request-description string                              User-provided service description should be of maximum length 375
      --service-profile-request-environments string                             Provider environments associated with this IC_PROFILE service profile. <font color=\"red\"> <sup color='red'>Beta</sup></font> (JSON array)
      --service-profile-request-href string                                     Service Profile URI response attribute
      --service-profile-request-last-mile-config-additional-properties string   service-profile-request-last-mile-config-additional-properties (JSON)
      --service-profile-request-last-mile-config-api-integration string         service-profile-request-last-mile-config-api-integration (JSON)
      --service-profile-request-last-mile-config-product-catalogs string        Last-mile provider catalogs. (JSON array)
      --service-profile-request-marketing-info-additional-properties string     service-profile-request-marketing-info-additional-properties (JSON)
      --service-profile-request-marketing-info-logo string                      Logo file name
      --service-profile-request-marketing-info-process-steps string             service-profile-request-marketing-info-process-steps (JSON array)
      --service-profile-request-marketing-info-promotion[=true|false]           Profile promotion on marketplace
      --service-profile-request-metros string                                   Derived response attribute. (JSON array)
      --service-profile-request-name string                                     Customer-assigned service profile name
      --service-profile-request-notifications string                            Recipients of notifications on service profile change (JSON array)
      --service-profile-request-ports string                                    service-profile-request-ports (JSON array)
      --service-profile-request-project-additional-properties string            service-profile-request-project-additional-properties (JSON)
      --service-profile-request-project-id string                               service-profile-request-project-id
      --service-profile-request-project-project-id string                       Subscriber-assigned project ID
      --service-profile-request-self-profile[=true|false]                       response attribute indicates whether the profile belongs to the same organization as the api-invoker.
      --service-profile-request-tags string                                     service-profile-request-tags (JSON array)
      --service-profile-request-type string                                     service-profile-request-type
      --service-profile-request-uuid string                                     Equinix-assigned service profile identifier
      --service-profile-request-virtual-devices string                          service-profile-request-virtual-devices (JSON array)
      --service-profile-request-visibility string                               service-profile-request-visibility
```

## create-service-profile-action

Create Service Profile Action

This API provides capability to accept/reject service profile update requests

Use --request flag to provide optional JSON payload fields.

```
equinix fabric service-profiles create-service-profile-action [flags]
```

**Options**

```
      --request string                                                JSON payload for additional optional fields not exposed as flags
      --service-profile-action-request-additional-properties string   service-profile-action-request-additional-properties (JSON)
      --service-profile-action-request-description string             Action description
      --service-profile-action-request-type string                    Action type. Example values: PROFILE_UPDATE_ACCEPTANCE, PROFILE_UPDATE_REJECTION
      --service-profile-id string                                     Service Profile UUID (required)
```

## delete-service-profile-by-uuid

Delete Service Profile

delete Service Profile by UUID

Use --request flag to provide optional JSON payload fields.

```
equinix fabric service-profiles delete-service-profile-by-uuid [flags]
```

**Options**

```
      --request string              JSON payload for request body fields
      --service-profile-id string   Service Profile UUID (required)
```

## get-service-profile-by-uuid

Get Service Profile

Get service profile by UUID. View Point parameter if set to zSide will give seller's view of the profile otherwise buyer's view

Use --request flag to provide optional JSON payload fields.

```
equinix fabric service-profiles get-service-profile-by-uuid [flags]
```

**Options**

```
      --request string              JSON payload for additional optional fields not exposed as flags
      --service-profile-id string   Service Profile UUID (required)
      --view-point string           view-point field
```

## get-service-profile-environments-by-uuid

Get Service Profile Environments

Get service profile provider environments by UUID (Beta)

Use --request flag to provide optional JSON payload fields.

```
equinix fabric service-profiles get-service-profile-environments-by-uuid [flags]
```

**Options**

```
      --limit int                   limit field
      --offset int                  offset field
      --request string              JSON payload for additional optional fields not exposed as flags
      --service-profile-id string   Service Profile UUID (required)
```

## get-service-profile-metros-by-uuid

Get Service Profile Metros

Get service profile metros by UUID

Use --request flag to provide optional JSON payload fields.

```
equinix fabric service-profiles get-service-profile-metros-by-uuid [flags]
```

**Options**

```
      --limit int                   limit field
      --offset int                  offset field
      --request string              JSON payload for additional optional fields not exposed as flags
      --service-profile-id string   Service Profile UUID (required)
```

## list-service-profiles

List Service Profiles

The API request returns all Equinix Fabric Service Profiles in accordance with the view point requested

Use --request flag to provide optional JSON payload fields.

```
equinix fabric service-profiles list-service-profiles [flags]
```

**Options**

```
      --limit int           limit field
      --offset int          offset field
      --request string      JSON payload for additional optional fields not exposed as flags
      --view-point string   view-point field
```

## put-service-profile-by-uuid

Replace Service Profile

This API request replaces a service profile definition

Use --request flag to provide optional JSON payload fields.

```
equinix fabric service-profiles put-service-profile-by-uuid [flags]
```

**Options**

```
      --if-match string                                                         if-match field
      --request string                                                          JSON payload for additional optional fields not exposed as flags
      --service-profile-id string                                               Service Profile UUID (required)
      --service-profile-request-access-point-type-configs string                service-profile-request-access-point-type-configs (JSON array)
      --service-profile-request-additional-properties string                    service-profile-request-additional-properties (JSON)
      --service-profile-request-allowed-emails string                           service-profile-request-allowed-emails (JSON array)
      --service-profile-request-custom-fields string                            service-profile-request-custom-fields (JSON array)
      --service-profile-request-description string                              User-provided service description should be of maximum length 375
      --service-profile-request-environments string                             Provider environments associated with this IC_PROFILE service profile. <font color=\"red\"> <sup color='red'>Beta</sup></font> (JSON array)
      --service-profile-request-href string                                     Service Profile URI response attribute
      --service-profile-request-last-mile-config-additional-properties string   service-profile-request-last-mile-config-additional-properties (JSON)
      --service-profile-request-last-mile-config-api-integration string         service-profile-request-last-mile-config-api-integration (JSON)
      --service-profile-request-last-mile-config-product-catalogs string        Last-mile provider catalogs. (JSON array)
      --service-profile-request-marketing-info-additional-properties string     service-profile-request-marketing-info-additional-properties (JSON)
      --service-profile-request-marketing-info-logo string                      Logo file name
      --service-profile-request-marketing-info-process-steps string             service-profile-request-marketing-info-process-steps (JSON array)
      --service-profile-request-marketing-info-promotion[=true|false]           Profile promotion on marketplace
      --service-profile-request-metros string                                   Derived response attribute. (JSON array)
      --service-profile-request-name string                                     Customer-assigned service profile name
      --service-profile-request-notifications string                            Recipients of notifications on service profile change (JSON array)
      --service-profile-request-ports string                                    service-profile-request-ports (JSON array)
      --service-profile-request-project-additional-properties string            service-profile-request-project-additional-properties (JSON)
      --service-profile-request-project-id string                               service-profile-request-project-id
      --service-profile-request-project-project-id string                       Subscriber-assigned project ID
      --service-profile-request-self-profile[=true|false]                       response attribute indicates whether the profile belongs to the same organization as the api-invoker.
      --service-profile-request-tags string                                     service-profile-request-tags (JSON array)
      --service-profile-request-type string                                     service-profile-request-type
      --service-profile-request-uuid string                                     Equinix-assigned service profile identifier
      --service-profile-request-virtual-devices string                          service-profile-request-virtual-devices (JSON array)
      --service-profile-request-visibility string                               service-profile-request-visibility
```

## search-service-profiles

Search Service Profiles

Search service profiles by search criteria

Use --request flag to provide optional JSON payload fields.

```
equinix fabric service-profiles search-service-profiles [flags]
```

**Options**

```
      --request string                                                                   JSON payload for additional optional fields not exposed as flags
      --service-profile-search-request-additional-properties string                      service-profile-search-request-additional-properties (JSON)
      --service-profile-search-request-filter-service-profile-and-filter string          service-profile-search-request-filter-service-profile-and-filter (JSON)
      --service-profile-search-request-filter-service-profile-simple-expression string   service-profile-search-request-filter-service-profile-simple-expression (JSON)
      --service-profile-search-request-pagination-additional-properties string           service-profile-search-request-pagination-additional-properties (JSON)
      --service-profile-search-request-pagination-limit int                              Number of elements to be requested per page. Number must be between 1 and 100, and the default is 20.
      --service-profile-search-request-pagination-offset int                             Index of the first element.
      --service-profile-search-request-sort string                                       service-profile-search-request-sort (JSON array)
      --view-point string                                                                view-point field
```

## service-profile-environment-action

Create Service Profile Environment Action

This API provides capability to perform actions on a service profile environment, such as validating an activation key. (Beta)

Use --request flag to provide optional JSON payload fields.

```
equinix fabric service-profiles service-profile-environment-action [flags]
```

**Options**

```
      --environment-action-request-additional-properties string               environment-action-request-additional-properties (JSON)
      --environment-action-request-key-details-account-id string              Account identifier
      --environment-action-request-key-details-additional-properties string   environment-action-request-key-details-additional-properties (JSON)
      --environment-action-request-key-details-bandwidth int                  Bandwidth in Mbps
      --environment-action-request-key-details-provider-id string             AWS Connection identifier
      --environment-action-request-key-details-region string                  Cloud provider region identifier
      --environment-action-request-key-details-value string                   Provider Encoded activation key
      --environment-action-request-type string                                environment-action-request-type
      --environment-id string                                                 Provider Environment Reference (required)
      --request string                                                        JSON payload for additional optional fields not exposed as flags
      --service-profile-id string                                             Service Profile UUID (required)
```

## update-service-profile-by-uuid

Update Service Profile

Update Service Profile by UUID

Use --request flag to provide optional JSON payload fields.

```
equinix fabric service-profiles update-service-profile-by-uuid [flags]
```

**Options**

```
      --request string                            JSON payload for additional optional fields not exposed as flags
      --service-profile-id string                 Service Profile UUID (required)
      --service-profile-update-operation string   service-profile-update-operation field (JSON or string)
```
