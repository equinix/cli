# equinix networkedge device-link-groups-and-connections

Manage device-link-groups-and-connections resources

Commands for managing device-link-groups-and-connections resources in the API

## Global options

```
      --config string        config file (default is $HOME/.config/equinix/equinix.yaml)
      --debug[=true|false]   Enable debug logging for HTTP requests
  -f, --format string        Format to use for output (json or yaml) (default "json")
```

## Commands

| Command | Description |
| --- | --- |
| [create-device-link-group](#create-device-link-group) | Create Device Link |
| [delete-device-link-group-by-uuid](#delete-device-link-group-by-uuid) | Delete Device Link By Uuid |
| [get-device-link-group-by-uuid](#get-device-link-group-by-uuid) | Get Device Link By Uuid |
| [get-device-link-groups](#get-device-link-groups) | Get Device Links |
| [update-device-link-group-by-uuid](#update-device-link-group-by-uuid) | Update Device Link By Uuid |

## create-device-link-group

Create Device Link

Call this API to create a device link between virtual devices. You can include any devices that are registered and provisioned.

Use --request flag to provide optional JSON payload fields.

```
equinix networkedge device-link-groups-and-connections create-device-link-group [flags]
```

**Options**

```
      --device-link-group-additional-properties string   device-link-group-additional-properties (JSON)
      --device-link-group-group-name string              Group name.
      --device-link-group-link-devices string            An array of devices to link. (JSON array)
      --device-link-group-metro-links string             An array of links. (JSON array)
      --device-link-group-redundancy-type string         device-link-group-redundancy-type
      --device-link-group-subnet string                  Subnet of the link group.
      --request string                                   JSON payload for additional optional fields not exposed as flags
```

## delete-device-link-group-by-uuid

Delete Device Link By Uuid

This method deletes a device link group. Authorization checks are performed on the users of this API.

Use --request flag to provide optional JSON payload fields.

```
equinix networkedge device-link-groups-and-connections delete-device-link-group-by-uuid [flags]
```

**Options**

```
      --request string   JSON payload for request body fields
      --uuid string      Unique Id of a device link group. (required)
```

## get-device-link-group-by-uuid

Get Device Link By Uuid

This API will return a device link by its unique Id. Authorization checks are performed on the users of this API.

Use --request flag to provide optional JSON payload fields.

```
equinix networkedge device-link-groups-and-connections get-device-link-group-by-uuid [flags]
```

**Options**

```
      --request string   JSON payload for request body fields
      --uuid string      Unique Id of a device link group. (required)
```

## get-device-link-groups

Get Device Links

This method returns device links. You can link any two or more devices that are registered and provisioned.

Use --request flag to provide optional JSON payload fields.

```
equinix networkedge device-link-groups-and-connections get-device-link-groups [flags]
```

**Options**

```
      --account-ucm-id string        account-ucm-id field
      --group-name string            group-name field
      --group-uuid string            group-uuid field
      --limit int                    limit field
      --metro string                 metro field
      --offset int                   offset field
      --project-ids string           project-ids field
      --request string               JSON payload for additional optional fields not exposed as flags
      --virtual-device-uuid string   virtual-device-uuid field
```

## update-device-link-group-by-uuid

Update Device Link By Uuid

Call this API to update a device link. Authorization checks are performed on the users of this API.

Use --request flag to provide optional JSON payload fields.

```
equinix networkedge device-link-groups-and-connections update-device-link-group-by-uuid [flags]
```

**Options**

```
      --device-link-group-additional-properties string   device-link-group-additional-properties (JSON)
      --device-link-group-group-name string              Group name.
      --device-link-group-link-devices string            An array of devices to link. (JSON array)
      --device-link-group-metro-links string             An array of links. (JSON array)
      --device-link-group-redundancy-type string         device-link-group-redundancy-type
      --device-link-group-subnet string                  Subnet of the link group.
      --request string                                   JSON payload for additional optional fields not exposed as flags
      --uuid string                                      Unique Id of a device link group. (required)
```
