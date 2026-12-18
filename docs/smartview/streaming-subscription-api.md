# equinix smartview streaming-subscription-api

Manage streaming-subscription-api resources

Commands for managing streaming-subscription-api resources in the API

## Global options

```
      --config string        config file (default is $HOME/.config/equinix/equinix.yaml)
      --debug[=true|false]   Enable debug logging for HTTP requests
  -f, --format string        Format to use for output (json or yaml) (default "json")
```

## Commands

| Command | Description |
| --- | --- |
| [create-subscription](#create-subscription) | Create subscription endpoint |
| [delete-subscription-by-id](#delete-subscription-by-id) | Delete subscription |
| [get-all-subscriptions](#get-all-subscriptions) | Retrieve all subscriptions |
| [get-certificate](#get-certificate) | Get subscription certificate endpoint |
| [get-subscription-by-id](#get-subscription-by-id) | Retrieve subscription by ID |
| [get-subscription-data](#get-subscription-data) | Retrieve subscription data via REST |
| [update-subscription](#update-subscription) | Update subscription |

## create-subscription

Create subscription endpoint

The endpoint allows users to define and create a new streaming subscription for a given organization.

Use --request flag to provide optional JSON payload fields.

```
equinix smartview streaming-subscription-api create-subscription [flags]
```

**Options**

```
      --request string                                                           JSON payload for additional optional fields not exposed as flags
      --subscription-request-additional-properties string                        subscription-request-additional-properties (JSON)
      --subscription-request-channel-additional-properties string                subscription-request-channel-additional-properties (JSON)
      --subscription-request-channel-aws-iot-core-channel-configuration string   subscription-request-channel-aws-iot-core-channel-configuration (JSON)
      --subscription-request-channel-azure-channel-configuration string          subscription-request-channel-azure-channel-configuration (JSON)
      --subscription-request-channel-channel-type string                         subscription-request-channel-channel-type
      --subscription-request-channel-rest-channel-configuration Location         The configuration for a 'REST' channel. No parameters are required; send an empty object. Use the subscription ID returned in the Location header to consume the real-time feed from the Equinix API. (JSON)
      --subscription-request-channel-webhook-channel-configuration string        subscription-request-channel-webhook-channel-configuration (JSON)
      --subscription-request-message-type-additional-properties string           subscription-request-message-type-additional-properties (JSON)
      --subscription-request-message-type-asset string                           List of asset message type to subscribe (JSON array)
      --subscription-request-message-type-custom-alert string                    List of custom alert message type to subscribe (JSON array)
      --subscription-request-message-type-environmental string                   List of environmental message type to subscribe (JSON array)
      --subscription-request-message-type-metered-power string                   List of metered power message type to subscribe (JSON array)
      --subscription-request-message-type-power string                           List of power message type to subscribe (JSON array)
      --subscription-request-message-type-system-alert string                    List of system alert message type to subscribe (JSON array)
```

## delete-subscription-by-id

Delete subscription

This endpoint allows users to delete and remove an existing streaming subscription for a given organization.

Use --request flag to provide optional JSON payload fields.

```
equinix smartview streaming-subscription-api delete-subscription-by-id [flags]
```

**Options**

```
      --id string        id (required)
      --request string   JSON payload for request body fields
```

## get-all-subscriptions

Retrieve all subscriptions

This endpoint allows users to fetch details for all streaming subscriptions for a given organization.

Use --request flag to provide optional JSON payload fields.

```
equinix smartview streaming-subscription-api get-all-subscriptions [flags]
```

**Options**

```
      --request string   JSON payload for request body fields
```

## get-certificate

Get subscription certificate endpoint

The Certificate endpoint allows users to retrieve certificates based on the specified channelType (AWS_IOT_CORE and WEBHOOK)

Use --request flag to provide optional JSON payload fields.

```
equinix smartview streaming-subscription-api get-certificate [flags]
```

**Options**

```
      --channel-type string   channel-type field
      --request string        JSON payload for additional optional fields not exposed as flags
```

## get-subscription-by-id

Retrieve subscription by ID

This endpoint allows users to fetch details for a given streaming subscription for a given organization.

Use --request flag to provide optional JSON payload fields.

```
equinix smartview streaming-subscription-api get-subscription-by-id [flags]
```

**Options**

```
      --id string        id (required)
      --request string   JSON payload for request body fields
```

## get-subscription-data

Retrieve subscription data via REST

This endpoint allows users to obtain API+ near real time data via a simple REST endpoint by employing subscription ID alongside other specified criteria, enabling a comprehensive and targeted approach to data retrieval. Subscription data endpoint works for the REST Channel only.

Use --request flag to provide optional JSON payload fields.

```
equinix smartview streaming-subscription-api get-subscription-data [flags]
```

**Options**

```
      --ibxs string              ibxs field (JSON or string)
      --limit int                limit field
      --message-types string     message-types field (JSON or string)
      --offset int               offset field
      --request string           JSON payload for additional optional fields not exposed as flags
      --stream-ids string        stream-ids field (JSON or string)
      --subscription-id string   Subscription ID (required)
```

## update-subscription

Update subscription

This endpoint allows users to modify and update an existing streaming subscription for a given organization. Request payload replaces current subscription.

Use --request flag to provide optional JSON payload fields.

```
equinix smartview streaming-subscription-api update-subscription [flags]
```

**Options**

```
      --id string                                                                id (required)
      --request string                                                           JSON payload for additional optional fields not exposed as flags
      --subscription-request-additional-properties string                        subscription-request-additional-properties (JSON)
      --subscription-request-channel-additional-properties string                subscription-request-channel-additional-properties (JSON)
      --subscription-request-channel-aws-iot-core-channel-configuration string   subscription-request-channel-aws-iot-core-channel-configuration (JSON)
      --subscription-request-channel-azure-channel-configuration string          subscription-request-channel-azure-channel-configuration (JSON)
      --subscription-request-channel-channel-type string                         subscription-request-channel-channel-type
      --subscription-request-channel-rest-channel-configuration Location         The configuration for a 'REST' channel. No parameters are required; send an empty object. Use the subscription ID returned in the Location header to consume the real-time feed from the Equinix API. (JSON)
      --subscription-request-channel-webhook-channel-configuration string        subscription-request-channel-webhook-channel-configuration (JSON)
      --subscription-request-message-type-additional-properties string           subscription-request-message-type-additional-properties (JSON)
      --subscription-request-message-type-asset string                           List of asset message type to subscribe (JSON array)
      --subscription-request-message-type-custom-alert string                    List of custom alert message type to subscribe (JSON array)
      --subscription-request-message-type-environmental string                   List of environmental message type to subscribe (JSON array)
      --subscription-request-message-type-metered-power string                   List of metered power message type to subscribe (JSON array)
      --subscription-request-message-type-power string                           List of power message type to subscribe (JSON array)
      --subscription-request-message-type-system-alert string                    List of system alert message type to subscribe (JSON array)
```
