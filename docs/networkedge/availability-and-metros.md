# equinix networkedge availability-and-metros

Manage availability-and-metros resources

Commands for managing availability-and-metros resources in the API

## Global options

```
      --config string        config file (default is $HOME/.config/equinix/equinix.yaml)
      --debug[=true|false]   Enable debug logging for HTTP requests
  -f, --format string        Format to use for output (json or yaml) (default "json")
```

## Commands

| Command | Description |
| --- | --- |
| [create-agreement](#create-agreement) | Create an agreement |
| [get-accounts-with-status](#get-accounts-with-status) | List Accounts by Metro |
| [get-agreement-status](#get-agreement-status) | Get Agreement Status |
| [get-allowed-interfaces](#get-allowed-interfaces) | List Allowed Interfaces |
| [get-metros](#get-metros) | List Available Metros |
| [get-notifications](#get-notifications) | Get Downtime Notifications |
| [get-order-summary](#get-order-summary) | Get Order Summary |
| [get-order-terms](#get-order-terms) | Get Order Terms |
| [get-public-keys](#get-public-keys) | Get Public Keys |
| [get-vendor-terms](#get-vendor-terms) | Get Vendor Terms |
| [get-virtual-device-types](#get-virtual-device-types) | List Device Types |
| [post-public-key](#post-public-key) | Create Public Key |
| [retrieve-price](#retrieve-price) | Calculate Price |
| [update-license-token](#update-license-token) | Update License Token/ID/Code |
| [upload-file](#upload-file) | Upload File |
| [upload-license](#upload-license) | Upload License File |
| [upload-license-for-device](#upload-license-for-device) | Upload License for a Virtual Device |

## create-agreement

Create an agreement

Call this API to post an agreement. The authorization token and content-type are the only headers that are passed to this API and a response is received based on the values passed.

Use --request flag to provide optional JSON payload fields.

```
equinix networkedge availability-and-metros create-agreement [flags]
```

**Options**

```
      --agreement-accept-request-account-number string          Account number.
      --agreement-accept-request-additional-properties string   agreement-accept-request-additional-properties (JSON)
      --agreement-accept-request-apttus-id string               The version number of the agreement.
      --request string                                          JSON payload for additional optional fields not exposed as flags
```

## get-accounts-with-status

List Accounts by Metro

Gets accounts by metro. You must have an account in a metro to create a virtual device there. To create an account go to "accountCreateUrl".

Use --request flag to provide optional JSON payload fields.

```
equinix networkedge availability-and-metros get-accounts-with-status [flags]
```

**Options**

```
      --account-ucm-id string   account-ucm-id field
      --metro string            Metro region for which you want to check your account status (required)
      --request string          JSON payload for additional optional fields not exposed as flags
```

## get-agreement-status

Get Agreement Status

Call this API to find out the status of your agreement, whether it is valid or not, or to just read the agreement terms.

Use --request flag to provide optional JSON payload fields.

```
equinix networkedge availability-and-metros get-agreement-status [flags]
```

**Options**

```
      --account-number string   account-number field
      --request string          JSON payload for additional optional fields not exposed as flags
```

## get-allowed-interfaces

List Allowed Interfaces

Returns the interface details for a device type with a chosen configuration. You must pass the device type as the path parameter.

Use --request flag to provide optional JSON payload fields.

```
equinix networkedge availability-and-metros get-allowed-interfaces [flags]
```

**Options**

```
      --cluster[=true|false]            cluster field
      --connectivity string             connectivity field
      --core int                        core field
      --device-management-type string   device-management-type field
      --device-type string              VM. (required)
      --flavor string                   flavor field
      --memory int                      memory field
      --mode string                     mode field
      --request string                  JSON payload for additional optional fields not exposed as flags
      --sdwan[=true|false]              sdwan field
      --software-pkg string             software-pkg field
      --unit string                     unit field
      --version string                  version field
```

## get-metros

List Available Metros

Gets the available list of metros where NE platform is available. Please note that an account must be created for each country where virtual devices are being purchased.

Use --request flag to provide optional JSON payload fields.

```
equinix networkedge availability-and-metros get-metros [flags]
```

**Options**

```
      --limit int        limit field
      --offset int       offset field
      --region string    region field
      --request string   JSON payload for additional optional fields not exposed as flags
```

## get-notifications

Get Downtime Notifications

Returns all planned and unplanned downtime notifications related to APIs and infrastructure. Please pass a token in the header.

Use --request flag to provide optional JSON payload fields.

```
equinix networkedge availability-and-metros get-notifications [flags]
```

**Options**

```
      --request string   JSON payload for request body fields
```

## get-order-summary

Get Order Summary

Gets the order summary as a printable pdf file. This API helps customers who have to go through a PO process at their end to make a purchase and need a formal quote

Use --request flag to provide optional JSON payload fields.

```
equinix networkedge availability-and-metros get-order-summary [flags]
```

**Options**

```
      --account-number int                   account-number field
      --account-ucm-id string                account-ucm-id field
      --additional-bandwidth int             additional-bandwidth field
      --core int                             core field
      --device-management-type string        device-management-type field
      --license-type string                  license-type field
      --metro string                         metro field
      --ordering-contact string              ordering-contact field
      --request string                       JSON payload for additional optional fields not exposed as flags
      --secondary-account-number int         secondary-account-number field
      --secondary-additional-bandwidth int   secondary-additional-bandwidth field
      --secondary-metro string               secondary-metro field
      --software-package string              software-package field
      --term-length string                   term-length field
      --throughput int                       throughput field
      --throughput-unit string               throughput-unit field
      --vendor-package string                vendor-package field
      --virtual-device-uuid string           virtual-device-uuid field
```

## get-order-terms

Get Order Terms

Retrieves the terms and conditions of orders. Please read the terms and conditions before placing an order.

Use --request flag to provide optional JSON payload fields.

```
equinix networkedge availability-and-metros get-order-terms [flags]
```

**Options**

```
      --request string   JSON payload for request body fields
```

## get-public-keys

Get Public Keys

Returns the SSH public keys associated with this organization. If you are a reseller, please pass the account number of you customer to get the public keys.

Use --request flag to provide optional JSON payload fields.

```
equinix networkedge availability-and-metros get-public-keys [flags]
```

**Options**

```
      --account-ucm-id string   account-ucm-id field
      --project-ids string      project-ids field
      --request string          JSON payload for additional optional fields not exposed as flags
```

## get-vendor-terms

Get Vendor Terms

Returns a link to a vendor's terms. The term "vendor" refers to the vendor of a virtual device on the Network Edge platform.

Use --request flag to provide optional JSON payload fields.

```
equinix networkedge availability-and-metros get-vendor-terms [flags]
```

**Options**

```
      --license-type string     license-type field
      --request string          JSON payload for additional optional fields not exposed as flags
      --vendor-package string   vendor-package field
```

## get-virtual-device-types

List Device Types

Returns device types (e.g., routers and firewalls) that can be launched on the NE platform.

Use --request flag to provide optional JSON payload fields.

```
equinix networkedge availability-and-metros get-virtual-device-types [flags]
```

**Options**

```
      --category string           category field
      --device-type-code string   device-type-code field
      --limit int                 limit field
      --offset int                offset field
      --project-id string         project-id field
      --request string            JSON payload for additional optional fields not exposed as flags
```

## post-public-key

Create Public Key

Creates a public key. If you are a reseller, pass the account number of your customer to create a key-name and key-value pair.

Use --request flag to provide optional JSON payload fields.

```
equinix networkedge availability-and-metros post-public-key [flags]
```

**Options**

```
      --public-key-request-additional-properties string   public-key-request-additional-properties (JSON)
      --public-key-request-key-name string                Key name
      --public-key-request-key-type string                public-key-request-key-type
      --public-key-request-key-value string               Key value
      --request string                                    JSON payload for additional optional fields not exposed as flags
```

## retrieve-price

Calculate Price

Returns the price of a virtual device and license based on account number and other fields. Please note that the listed price does not include the price of any optional features added to the device, some of which are charged.

Use --request flag to provide optional JSON payload fields.

```
equinix networkedge availability-and-metros retrieve-price [flags]
```

**Options**

```
      --account-number int                   account-number field
      --account-ucm-id string                account-ucm-id field
      --additional-bandwidth int             additional-bandwidth field
      --core int                             core field
      --device-management-type string        device-management-type field
      --license-type string                  license-type field
      --metro string                         metro field
      --ordering-contact string              ordering-contact field
      --request string                       JSON payload for additional optional fields not exposed as flags
      --secondary-account-number int         secondary-account-number field
      --secondary-additional-bandwidth int   secondary-additional-bandwidth field
      --secondary-metro string               secondary-metro field
      --software-package string              software-package field
      --term-length string                   term-length field
      --throughput int                       throughput field
      --throughput-unit string               throughput-unit field
      --vendor-package string                vendor-package field
      --virtual-device-uuid string           virtual-device-uuid field
```

## update-license-token

Update License Token/ID/Code

If you want to bring your own license (BYOL), you can use this API to post or update a license token after a virtual device is created.

Use --request flag to provide optional JSON payload fields.

```
equinix networkedge availability-and-metros update-license-token [flags]
```

**Options**

```
      --request string                         JSON payload for additional optional fields not exposed as flags
      --request-additional-properties string   request-additional-properties (JSON)
      --request-token string                   request-token
      --uuid string                            Unique Id of a virtual device (required)
```

## upload-file

Upload File

Uploads a license or an initialization file. You can use this API to upload your bootstrap file generated from the Aviatrix controller portal. The response includes the unique ID of the uploaded file.

Use --request flag to provide optional JSON payload fields.

```
equinix networkedge availability-and-metros upload-file [flags]
```

**Options**

```
      --device-management-type string   device-management-type field
      --device-type-code string         device-type-code field
      --license-type string             license-type field
      --metro-code string               metro-code field
      --process-type string             process-type field
      --request string                  JSON payload for additional optional fields not exposed as flags
```

## upload-license

Upload License File

In case you want to bring your own license (BYOL), you can use this API to post a license file before creating a virtual device.

Use --request flag to provide optional JSON payload fields.

```
equinix networkedge availability-and-metros upload-license [flags]
```

**Options**

```
      --device-type-code string   device-type-code field
      --license-type string       license-type field
      --metro-code string         metro-code field
      --project-id string         project-id field
      --request string            JSON payload for additional optional fields not exposed as flags
```

## upload-license-for-device

Upload License for a Virtual Device

In case you want to bring your own license and have already created a virtual device, use this API to post a license file. You can also use this API to renew a license that is about to expire.

Use --request flag to provide optional JSON payload fields.

```
equinix networkedge availability-and-metros upload-license-for-device [flags]
```

**Options**

```
      --project-id string   project-id field
      --request string      JSON payload for additional optional fields not exposed as flags
      --uuid string         Unique Id of a virtual device (required)
```
