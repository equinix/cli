# equinix smarthands smarthands

Manage smarthands resources

Commands for managing smarthands resources in the API

## Global options

```
      --config string        config file (default is $HOME/.config/equinix/equinix.yaml)
      --debug[=true|false]   Enable debug logging for HTTP requests
  -f, --format string        Format to use for output (json or yaml) (default "json")
```

## Commands

| Command | Description |
| --- | --- |
| [get-location](#get-location) | Get locations(ibx, cage) details for placing smart hands based on smart hands permission for user |
| [handle-smart-hand-cable-request-order](#handle-smart-hand-cable-request-order) | This API is used to request cables per your specifications for your equipment. |
| [handle-smart-hand-cage-cleanup-order](#handle-smart-hand-cage-cleanup-order) | Request trash removal or cage cleanup |
| [handle-smart-hand-cage-escort-order](#handle-smart-hand-cage-escort-order) | Request a patch cable to be moved between devices |
| [handle-smart-hand-locate-package-order](#handle-smart-hand-locate-package-order) | Get the location of your package(s) at an IBX. |
| [handle-smart-hand-move-jumper-cable-order](#handle-smart-hand-move-jumper-cable-order) | This API is used to request a patch cable to be moved between devices. |
| [handle-smart-hand-order](#handle-smart-hand-order) | Request equipment installation per your specifications by an IBX Technician |
| [handle-smart-hand-others-order](#handle-smart-hand-others-order) | Request a Smart Hands order not listed in catalogue |
| [handle-smart-hand-patch-cable-install-order](#handle-smart-hand-patch-cable-install-order) | Request installation of a cross connect patch cable by an IBX Technician. |
| [handle-smart-hand-patch-cable-removal-order](#handle-smart-hand-patch-cable-removal-order) | Request removal of a cross connect cable by an IBX Technician. |
| [handle-smart-hand-pictures-document-order](#handle-smart-hand-pictures-document-order) | Request an IBX Technician to provide cage-related pictures or documentation. |
| [handle-smart-hand-run-jumper-cable-order](#handle-smart-hand-run-jumper-cable-order) | This API is used to request a jumper cable to be ran between devices. |
| [handle-smart-hand-shipment-unpack-order](#handle-smart-hand-shipment-unpack-order) | Request inbound shipment unpacking and packaging disposal. |
| [smart-hand-types](#smart-hand-types) | All supported smart hands types API. |

## get-location

Get locations(ibx, cage) details for placing smart hands based on smart hands permission for user

Get locations(ibx, cage) details for placing smart hands based on smart hands permission for user

Use --request flag to provide optional JSON payload fields.

```
equinix smarthands smarthands get-location [flags]
```

**Options**

```
      --authorization string   authorization field
      --cages string           cages field
      --detail[=true|false]    detail field
      --ibxs string            ibxs field
      --request string         JSON payload for additional optional fields not exposed as flags
```

## handle-smart-hand-cable-request-order

This API is used to request cables per your specifications for your equipment.

This API is used to request cables per your specifications for your equipment.

Use --request flag to provide optional JSON payload fields.

```
equinix smarthands smarthands handle-smart-hand-cable-request-order [flags]
```

**Options**

```
      --authorization string                                authorization field
      --body-additional-properties string                   body-additional-properties (JSON)
      --body-attachments string                             Use this to pass uploaded attachments. Attachments need to be uploaded using the attachments API. Maximum size of an attachment is 2MB with the following formats - bmp, jpg, jpeg, gif, png, tif, tiff, txt, doc, docx, xls, xlsx, ppt, pps, ppsx, pdf, and vsd. (JSON array)
      --body-contacts string                                Use this array to pass ordering contact, notification contacts and technical contact. Only one ordering contact, technical contact is allowed. One or more notification contacts are allowed. Ordering and notification contacts are always registered customers with the customer portal. (JSON array)
      --body-customer-reference-number string               You may use numbers and text in this field to enter reference information for your records. This will also appear in your reports and details. You may use this information to search for this content on the submitted requests page.
      --body-ibx-location-additional-properties string      body-ibx-location-additional-properties (JSON)
      --body-ibx-location-cages string                      body-ibx-location-cages (JSON array)
      --body-ibx-location-ibx string                        body-ibx-location-ibx
      --body-purchase-order-additional-properties string    body-purchase-order-additional-properties (JSON)
      --body-purchase-order-number string                   Purchase Order Number
      --body-purchase-order-purchase-order-type string      body-purchase-order-purchase-order-type
      --body-schedule-additional-properties string          body-schedule-additional-properties (JSON)
      --body-schedule-requested-completion-date string      body-schedule-requested-completion-date (JSON)
      --body-schedule-requested-start-date string           body-schedule-requested-start-date (JSON)
      --body-schedule-schedule-type string                  body-schedule-schedule-type
      --body-service-details-additional-properties string   body-service-details-additional-properties (JSON)
      --body-service-details-connector-type string          body-service-details-connector-type
      --body-service-details-length string                  Length (feet/cm).
      --body-service-details-media-type string              body-service-details-media-type
      --body-service-details-quantity string                body-service-details-quantity
      --body-service-details-scope-of-work string           Enter any additional details that will help our technicians execute your request. You may also attach your scope of work as a document if you exceed the character limit in this field.
      --request string                                      JSON payload for additional optional fields not exposed as flags
```

## handle-smart-hand-cage-cleanup-order

Request trash removal or cage cleanup

This API is used to request trash removal or cage cleanup

Use --request flag to provide optional JSON payload fields.

```
equinix smarthands smarthands handle-smart-hand-cage-cleanup-order [flags]
```

**Options**

```
      --authorization string                                            authorization field
      --body-additional-properties string                               body-additional-properties (JSON)
      --body-attachments string                                         Use this to pass uploaded attachments. Attachments need to be uploaded using the attachments API. Maximum size of an attachment is 2MB with the following formats - bmp, jpg, jpeg, gif, png, tif, tiff, txt, doc, docx, xls, xlsx, ppt, pps, ppsx, pdf, and vsd. (JSON array)
      --body-contacts string                                            Use this array to pass ordering contact, notification contacts and technical contact. Only one ordering contact, technical contact is allowed. One or more notification contacts are allowed. Ordering and notification contacts are always registered customers with the customer portal. (JSON array)
      --body-customer-reference-number string                           You may use numbers and text in this field to enter reference information for your records. This will also appear in your reports and details. You may use this information to search for this content on the submitted requests page.
      --body-ibx-location-additional-properties string                  body-ibx-location-additional-properties (JSON)
      --body-ibx-location-cages string                                  body-ibx-location-cages (JSON array)
      --body-ibx-location-ibx string                                    body-ibx-location-ibx
      --body-purchase-order-additional-properties string                body-purchase-order-additional-properties (JSON)
      --body-purchase-order-number string                               Purchase Order Number
      --body-purchase-order-purchase-order-type string                  body-purchase-order-purchase-order-type
      --body-schedule-additional-properties string                      body-schedule-additional-properties (JSON)
      --body-schedule-requested-completion-date string                  body-schedule-requested-completion-date (JSON)
      --body-schedule-requested-start-date string                       body-schedule-requested-start-date (JSON)
      --body-schedule-schedule-type string                              body-schedule-schedule-type
      --body-service-details-additional-properties string               body-service-details-additional-properties (JSON)
      --body-service-details-damp-moist-mop-required[=true|false]       Is Damp Moist Mop Requested?
      --body-service-details-permission-to-discard-boxes[=true|false]   Permission To Discard Boxes?
      --body-service-details-scope-of-work string                       Enter any additional details that will help our technicians execute your request. You may also attach your scope of work as a document if you exceed the character limit in this field.
      --request string                                                  JSON payload for additional optional fields not exposed as flags
```

## handle-smart-hand-cage-escort-order

Request a patch cable to be moved between devices

This API is used to request a patch cable to be moved between devices

Use --request flag to provide optional JSON payload fields.

```
equinix smarthands smarthands handle-smart-hand-cage-escort-order [flags]
```

**Options**

```
      --authorization string                                            authorization field
      --body-additional-properties string                               body-additional-properties (JSON)
      --body-attachments string                                         Use this to pass uploaded attachments. Attachments need to be uploaded using the attachments API. Maximum size of an attachment is 2MB with the following formats - bmp, jpg, jpeg, gif, png, tif, tiff, txt, doc, docx, xls, xlsx, ppt, pps, ppsx, pdf, and vsd. (JSON array)
      --body-contacts string                                            Use this array to pass ordering contact, notification contacts and technical contact. Only one ordering contact, technical contact is allowed. One or more notification contacts are allowed. Ordering and notification contacts are always registered customers with the customer portal. (JSON array)
      --body-customer-reference-number string                           You may use numbers and text in this field to enter reference information for your records. This will also appear in your reports and details. You may use this information to search for this content on the submitted requests page.
      --body-ibx-location-additional-properties string                  body-ibx-location-additional-properties (JSON)
      --body-ibx-location-cages string                                  body-ibx-location-cages (JSON array)
      --body-ibx-location-ibx string                                    body-ibx-location-ibx
      --body-purchase-order-additional-properties string                body-purchase-order-additional-properties (JSON)
      --body-purchase-order-number string                               Purchase Order Number
      --body-purchase-order-purchase-order-type string                  body-purchase-order-purchase-order-type
      --body-schedule-additional-properties string                      body-schedule-additional-properties (JSON)
      --body-schedule-requested-completion-date string                  body-schedule-requested-completion-date (JSON)
      --body-schedule-requested-start-date string                       body-schedule-requested-start-date (JSON)
      --body-schedule-schedule-type string                              body-schedule-schedule-type
      --body-service-details-additional-properties string               body-service-details-additional-properties (JSON)
      --body-service-details-duration-visit string                      body-service-details-duration-visit
      --body-service-details-open-cabinet-for-visitor[=true|false]      Open the Cabinet for the Visitor?
      --body-service-details-scope-of-work string                       Enter any additional details that will help our technicians execute your request. You may also attach your scope of work as a document if you exceed the character limit in this field.
      --body-service-details-supervision-req-for-visitor[=true|false]   Supervision Required For the Visitor?
      --body-service-details-work-visit-order-number string             Work Visit Order Number
      --request string                                                  JSON payload for additional optional fields not exposed as flags
```

## handle-smart-hand-locate-package-order

Get the location of your package(s) at an IBX.

This API is used to get the location of your package(s) at an IBX.

Use --request flag to provide optional JSON payload fields.

```
equinix smarthands smarthands handle-smart-hand-locate-package-order [flags]
```

**Options**

```
      --authorization string                                authorization field
      --body-additional-properties string                   body-additional-properties (JSON)
      --body-attachments string                             Use this to pass uploaded attachments. Attachments need to be uploaded using the attachments API. Maximum size of an attachment is 2MB with the following formats - bmp, jpg, jpeg, gif, png, tif, tiff, txt, doc, docx, xls, xlsx, ppt, pps, ppsx, pdf, and vsd. (JSON array)
      --body-contacts string                                Use this array to pass ordering contact, notification contacts and technical contact. Only one ordering contact, technical contact is allowed. One or more notification contacts are allowed. Ordering and notification contacts are always registered customers with the customer portal. (JSON array)
      --body-customer-reference-number string               You may use numbers and text in this field to enter reference information for your records. This will also appear in your reports and details. You may use this information to search for this content on the submitted requests page.
      --body-ibx-location-additional-properties string      body-ibx-location-additional-properties (JSON)
      --body-ibx-location-cages string                      body-ibx-location-cages (JSON array)
      --body-ibx-location-ibx string                        body-ibx-location-ibx
      --body-purchase-order-additional-properties string    body-purchase-order-additional-properties (JSON)
      --body-purchase-order-number string                   Purchase Order Number
      --body-purchase-order-purchase-order-type string      body-purchase-order-purchase-order-type
      --body-schedule-additional-properties string          body-schedule-additional-properties (JSON)
      --body-schedule-requested-completion-date string      body-schedule-requested-completion-date (JSON)
      --body-schedule-requested-start-date string           body-schedule-requested-start-date (JSON)
      --body-schedule-schedule-type string                  body-schedule-schedule-type
      --body-service-details-additional-properties string   body-service-details-additional-properties (JSON)
      --body-service-details-package-description string     Package Description
      --body-service-details-possible-location string       Possible Location
      --body-service-details-scope-of-work string           Enter any additional details that will help our technicians execute your request. You may also attach your scope of work as a document if you exceed the character limit in this field.
      --body-service-details-shipment-order-number string   Inbound Shipment Order Number
      --body-service-details-tracking-number string         Tracking Number
      --request string                                      JSON payload for additional optional fields not exposed as flags
```

## handle-smart-hand-move-jumper-cable-order

This API is used to request a patch cable to be moved between devices.

This API is used to request a patch cable to be moved between devices.

Use --request flag to provide optional JSON payload fields.

```
equinix smarthands smarthands handle-smart-hand-move-jumper-cable-order [flags]
```

**Options**

```
      --authorization string                                 authorization field
      --body-additional-properties string                    body-additional-properties (JSON)
      --body-attachments string                              Use this to pass uploaded attachments. Attachments need to be uploaded using the attachments API. Maximum size of an attachment is 2MB with the following formats - bmp, jpg, jpeg, gif, png, tif, tiff, txt, doc, docx, xls, xlsx, ppt, pps, ppsx, pdf, and vsd. (JSON array)
      --body-contacts string                                 Use this array to pass ordering contact, notification contacts and technical contact. Only one ordering contact, technical contact is allowed. One or more notification contacts are allowed. Ordering and notification contacts are always registered customers with the customer portal. (JSON array)
      --body-customer-reference-number string                You may use numbers and text in this field to enter reference information for your records. This will also appear in your reports and details. You may use this information to search for this content on the submitted requests page.
      --body-ibx-location-additional-properties string       body-ibx-location-additional-properties (JSON)
      --body-ibx-location-cages string                       body-ibx-location-cages (JSON array)
      --body-ibx-location-ibx string                         body-ibx-location-ibx
      --body-purchase-order-additional-properties string     body-purchase-order-additional-properties (JSON)
      --body-purchase-order-number string                    Purchase Order Number
      --body-purchase-order-purchase-order-type string       body-purchase-order-purchase-order-type
      --body-schedule-additional-properties string           body-schedule-additional-properties (JSON)
      --body-schedule-requested-completion-date string       body-schedule-requested-completion-date (JSON)
      --body-schedule-requested-start-date string            body-schedule-requested-start-date (JSON)
      --body-schedule-schedule-type string                   body-schedule-schedule-type
      --body-service-details-additional-properties string    body-service-details-additional-properties (JSON)
      --body-service-details-cable-id string                 Enter Cable ID or ‘None’ if not applicable. This field is mandatory if 'Quantity' is 1.
      --body-service-details-current-device-details string   body-service-details-current-device-details (JSON)
      --body-service-details-new-device-details string       body-service-details-new-device-details (JSON)
      --body-service-details-quantity string                 body-service-details-quantity
      --body-service-details-scope-of-work string            Enter any additional details that will help our technicians execute your request. You may also attach your scope of work as a document if you exceed the character limit in this field.
      --request string                                       JSON payload for additional optional fields not exposed as flags
```

## handle-smart-hand-order

Request equipment installation per your specifications by an IBX Technician

Request equipment installation per your specifications by an IBX Technician

Use --request flag to provide optional JSON payload fields.

```
equinix smarthands smarthands handle-smart-hand-order [flags]
```

**Options**

```
      --authorization string                                                                     authorization field
      --body-additional-properties string                                                        body-additional-properties (JSON)
      --body-attachments string                                                                  Use this to pass uploaded attachments. Attachments need to be uploaded using the attachments API. Maximum size of an attachment is 2MB with the following formats - bmp, jpg, jpeg, gif, png, tif, tiff, txt, doc, docx, xls, xlsx, ppt, pps, ppsx, pdf, and vsd. (JSON array)
      --body-contacts string                                                                     Use this array to pass ordering contact, notification contacts and technical contact. Only one ordering contact, technical contact is allowed. One or more notification contacts are allowed. Ordering and notification contacts are always registered customers with the customer portal. (JSON array)
      --body-customer-reference-number string                                                    You may use numbers and text in this field to enter reference information for your records. This will also appear in your reports and details. You may use this information to search for this content on the submitted requests page.
      --body-ibx-location-additional-properties string                                           body-ibx-location-additional-properties (JSON)
      --body-ibx-location-cages string                                                           body-ibx-location-cages (JSON array)
      --body-ibx-location-ibx string                                                             body-ibx-location-ibx
      --body-purchase-order-additional-properties string                                         body-purchase-order-additional-properties (JSON)
      --body-purchase-order-number string                                                        Purchase Order Number
      --body-purchase-order-purchase-order-type string                                           body-purchase-order-purchase-order-type
      --body-schedule-additional-properties string                                               body-schedule-additional-properties (JSON)
      --body-schedule-requested-completion-date string                                           body-schedule-requested-completion-date (JSON)
      --body-schedule-requested-start-date string                                                body-schedule-requested-start-date (JSON)
      --body-schedule-schedule-type string                                                       body-schedule-schedule-type
      --body-service-details-additional-properties string                                        body-service-details-additional-properties (JSON)
      --body-service-details-device-location string                                              Device Location
      --body-service-details-elevation-drawing-attached[=true|false]                             Elevation drawing attached?
      --body-service-details-installation-point string                                           Installation Point
      --body-service-details-installed-equipment-photo-required[=true|false]                     Installed Equipment Photo Required?
      --body-service-details-mount-hardware-included[=true|false]                                Mount hardware included?
      --body-service-details-need-support-from-a-submarine-cable-station-engineer[=true|false]   This flag is only applicable to Submarine Cable IBXs
      --body-service-details-patch-devices[=true|false]                                          Patch Devices?
      --body-service-details-patching-info string                                                Patching info
      --body-service-details-power-it-on[=true|false]                                            Power it on?
      --body-service-details-scope-of-work string                                                Enter any additional details that will help our technicians execute your request. You may also attach your scope of work as a document if you exceed the character limit in this field.
      --request string                                                                           JSON payload for additional optional fields not exposed as flags
```

## handle-smart-hand-others-order

Request a Smart Hands order not listed in catalogue

This API is used to request a Smart Hands order not listed in catalogue

Use --request flag to provide optional JSON payload fields.

```
equinix smarthands smarthands handle-smart-hand-others-order [flags]
```

**Options**

```
      --authorization string                                authorization field
      --body-additional-properties string                   body-additional-properties (JSON)
      --body-attachments string                             Use this to pass uploaded attachments. Attachments need to be uploaded using the attachments API. Maximum size of an attachment is 2MB with the following formats - bmp, jpg, jpeg, gif, png, tif, tiff, txt, doc, docx, xls, xlsx, ppt, pps, ppsx, pdf, and vsd. (JSON array)
      --body-contacts string                                Use this array to pass ordering contact, notification contacts and technical contact. Only one ordering contact, technical contact is allowed. One or more notification contacts are allowed. Ordering and notification contacts are always registered customers with the customer portal. (JSON array)
      --body-customer-reference-number string               You may use numbers and text in this field to enter reference information for your records. This will also appear in your reports and details. You may use this information to search for this content on the submitted requests page.
      --body-ibx-location-additional-properties string      body-ibx-location-additional-properties (JSON)
      --body-ibx-location-cages string                      body-ibx-location-cages (JSON array)
      --body-ibx-location-ibx string                        body-ibx-location-ibx
      --body-purchase-order-additional-properties string    body-purchase-order-additional-properties (JSON)
      --body-purchase-order-number string                   Purchase Order Number
      --body-purchase-order-purchase-order-type string      body-purchase-order-purchase-order-type
      --body-schedule-additional-properties string          body-schedule-additional-properties (JSON)
      --body-schedule-requested-completion-date string      body-schedule-requested-completion-date (JSON)
      --body-schedule-requested-start-date string           body-schedule-requested-start-date (JSON)
      --body-schedule-schedule-type string                  body-schedule-schedule-type
      --body-service-details-additional-properties string   body-service-details-additional-properties (JSON)
      --body-service-details-scope-of-work string           Enter any additional details that will help our technicians execute your request. You may also attach your scope of work as a document if you exceed the character limit in this field.
      --request string                                      JSON payload for additional optional fields not exposed as flags
```

## handle-smart-hand-patch-cable-install-order

Request installation of a cross connect patch cable by an IBX Technician.

Request installation of a cross connect patch cable by an IBX Technician.

Use --request flag to provide optional JSON payload fields.

```
equinix smarthands smarthands handle-smart-hand-patch-cable-install-order [flags]
```

**Options**

```
      --authorization string                                authorization field
      --body-additional-properties string                   body-additional-properties (JSON)
      --body-attachments string                             Use this to pass uploaded attachments. Attachments need to be uploaded using the attachments API. Maximum size of an attachment is 2MB with the following formats - bmp, jpg, jpeg, gif, png, tif, tiff, txt, doc, docx, xls, xlsx, ppt, pps, ppsx, pdf, and vsd. (JSON array)
      --body-contacts string                                Use this array to pass ordering contact, notification contacts and technical contact. Only one ordering contact, technical contact is allowed. One or more notification contacts are allowed. Ordering and notification contacts are always registered customers with the customer portal. (JSON array)
      --body-customer-reference-number string               You may use numbers and text in this field to enter reference information for your records. This will also appear in your reports and details. You may use this information to search for this content on the submitted requests page.
      --body-ibx-location-additional-properties string      body-ibx-location-additional-properties (JSON)
      --body-ibx-location-cages string                      body-ibx-location-cages (JSON array)
      --body-ibx-location-ibx string                        body-ibx-location-ibx
      --body-purchase-order-additional-properties string    body-purchase-order-additional-properties (JSON)
      --body-purchase-order-number string                   Purchase Order Number
      --body-purchase-order-purchase-order-type string      body-purchase-order-purchase-order-type
      --body-schedule-additional-properties string          body-schedule-additional-properties (JSON)
      --body-schedule-requested-completion-date string      body-schedule-requested-completion-date (JSON)
      --body-schedule-requested-start-date string           body-schedule-requested-start-date (JSON)
      --body-schedule-schedule-type string                  body-schedule-schedule-type
      --body-service-details-additional-properties string   body-service-details-additional-properties (JSON)
      --body-service-details-cross-connects string          body-service-details-cross-connects (JSON array)
      --request string                                      JSON payload for additional optional fields not exposed as flags
```

## handle-smart-hand-patch-cable-removal-order

Request removal of a cross connect cable by an IBX Technician.

Request removal of a cross connect cable by an IBX Technician.

Use --request flag to provide optional JSON payload fields.

```
equinix smarthands smarthands handle-smart-hand-patch-cable-removal-order [flags]
```

**Options**

```
      --authorization string                                authorization field
      --body-additional-properties string                   body-additional-properties (JSON)
      --body-attachments string                             Use this to pass uploaded attachments. Attachments need to be uploaded using the attachments API. Maximum size of an attachment is 2MB with the following formats - bmp, jpg, jpeg, gif, png, tif, tiff, txt, doc, docx, xls, xlsx, ppt, pps, ppsx, pdf, and vsd. (JSON array)
      --body-contacts string                                Use this array to pass ordering contact, notification contacts and technical contact. Only one ordering contact, technical contact is allowed. One or more notification contacts are allowed. Ordering and notification contacts are always registered customers with the customer portal. (JSON array)
      --body-customer-reference-number string               You may use numbers and text in this field to enter reference information for your records. This will also appear in your reports and details. You may use this information to search for this content on the submitted requests page.
      --body-ibx-location-additional-properties string      body-ibx-location-additional-properties (JSON)
      --body-ibx-location-cages string                      body-ibx-location-cages (JSON array)
      --body-ibx-location-ibx string                        body-ibx-location-ibx
      --body-purchase-order-additional-properties string    body-purchase-order-additional-properties (JSON)
      --body-purchase-order-number string                   Purchase Order Number
      --body-purchase-order-purchase-order-type string      body-purchase-order-purchase-order-type
      --body-schedule-additional-properties string          body-schedule-additional-properties (JSON)
      --body-schedule-requested-completion-date string      body-schedule-requested-completion-date (JSON)
      --body-schedule-requested-start-date string           body-schedule-requested-start-date (JSON)
      --body-schedule-schedule-type string                  body-schedule-schedule-type
      --body-service-details-additional-properties string   body-service-details-additional-properties (JSON)
      --body-service-details-cross-connects string          body-service-details-cross-connects (JSON array)
      --request string                                      JSON payload for additional optional fields not exposed as flags
```

## handle-smart-hand-pictures-document-order

Request an IBX Technician to provide cage-related pictures or documentation.

Request an IBX Technician to provide cage-related pictures or documentation.

Use --request flag to provide optional JSON payload fields.

```
equinix smarthands smarthands handle-smart-hand-pictures-document-order [flags]
```

**Options**

```
      --authorization string                                       authorization field
      --body-additional-properties string                          body-additional-properties (JSON)
      --body-attachments string                                    Use this to pass uploaded attachments. Attachments need to be uploaded using the attachments API. Maximum size of an attachment is 2MB with the following formats - bmp, jpg, jpeg, gif, png, tif, tiff, txt, doc, docx, xls, xlsx, ppt, pps, ppsx, pdf, and vsd. (JSON array)
      --body-contacts string                                       Use this array to pass ordering contact, notification contacts and technical contact. Only one ordering contact, technical contact is allowed. One or more notification contacts are allowed. Ordering and notification contacts are always registered customers with the customer portal. (JSON array)
      --body-customer-reference-number string                      You may use numbers and text in this field to enter reference information for your records. This will also appear in your reports and details. You may use this information to search for this content on the submitted requests page.
      --body-ibx-location-additional-properties string             body-ibx-location-additional-properties (JSON)
      --body-ibx-location-cages string                             body-ibx-location-cages (JSON array)
      --body-ibx-location-ibx string                               body-ibx-location-ibx
      --body-purchase-order-additional-properties string           body-purchase-order-additional-properties (JSON)
      --body-purchase-order-number string                          Purchase Order Number
      --body-purchase-order-purchase-order-type string             body-purchase-order-purchase-order-type
      --body-schedule-additional-properties string                 body-schedule-additional-properties (JSON)
      --body-schedule-requested-completion-date string             body-schedule-requested-completion-date (JSON)
      --body-schedule-requested-start-date string                  body-schedule-requested-start-date (JSON)
      --body-schedule-schedule-type string                         body-schedule-schedule-type
      --body-service-details-additional-properties string          body-service-details-additional-properties (JSON)
      --body-service-details-camera-provided-by string             body-service-details-camera-provided-by
      --body-service-details-description string                    Descrption of the Photo/Document. If documentOnly is false, this field is mandatory.
      --body-service-details-document-only[=true|false]            Do you need documents or pictures? Set true if you need documents.
      --body-service-details-scope-of-work string                  Enter any additional details that will help our technicians execute your request. You may also attach your scope of work as a document if you exceed the character limit in this field.
      --body-service-details-specific-date-and-time[=true|false]   Would you like to request a specific date and time? If true, Scheduling should not be STANDARD. If documentOnly is false, this field is mandatory.
      --request string                                             JSON payload for additional optional fields not exposed as flags
```

## handle-smart-hand-run-jumper-cable-order

This API is used to request a jumper cable to be ran between devices.

This API is used to request a jumper cable to be ran between devices.

Use --request flag to provide optional JSON payload fields.

```
equinix smarthands smarthands handle-smart-hand-run-jumper-cable-order [flags]
```

**Options**

```
      --authorization string                                           authorization field
      --body-additional-properties string                              body-additional-properties (JSON)
      --body-attachments string                                        Use this to pass uploaded attachments. Attachments need to be uploaded using the attachments API. Maximum size of an attachment is 2MB with the following formats - bmp, jpg, jpeg, gif, png, tif, tiff, txt, doc, docx, xls, xlsx, ppt, pps, ppsx, pdf, and vsd. (JSON array)
      --body-contacts string                                           Use this array to pass ordering contact, notification contacts and technical contact. Only one ordering contact, technical contact is allowed. One or more notification contacts are allowed. Ordering and notification contacts are always registered customers with the customer portal. (JSON array)
      --body-customer-reference-number string                          You may use numbers and text in this field to enter reference information for your records. This will also appear in your reports and details. You may use this information to search for this content on the submitted requests page.
      --body-ibx-location-additional-properties string                 body-ibx-location-additional-properties (JSON)
      --body-ibx-location-cages string                                 body-ibx-location-cages (JSON array)
      --body-ibx-location-ibx string                                   body-ibx-location-ibx
      --body-purchase-order-additional-properties string               body-purchase-order-additional-properties (JSON)
      --body-purchase-order-number string                              Purchase Order Number
      --body-purchase-order-purchase-order-type string                 body-purchase-order-purchase-order-type
      --body-schedule-additional-properties string                     body-schedule-additional-properties (JSON)
      --body-schedule-requested-completion-date string                 body-schedule-requested-completion-date (JSON)
      --body-schedule-requested-start-date string                      body-schedule-requested-start-date (JSON)
      --body-schedule-schedule-type string                             body-schedule-schedule-type
      --body-service-details-additional-properties string              body-service-details-additional-properties (JSON)
      --body-service-details-cable-id string                           Cable ID
      --body-service-details-connector string                          body-service-details-connector
      --body-service-details-device-details string                     body-service-details-device-details (JSON array)
      --body-service-details-jumper-type string                        body-service-details-jumper-type
      --body-service-details-media-type string                         body-service-details-media-type
      --body-service-details-provide-tx-rx-light-levels[=true|false]   Provide Tx/Rx Light Levels
      --body-service-details-quantity string                           body-service-details-quantity
      --body-service-details-scope-of-work string                      Enter any additional details that will help our technicians execute your request. You may also attach your scope of work as a document if you exceed the character limit in this field.
      --request string                                                 JSON payload for additional optional fields not exposed as flags
```

## handle-smart-hand-shipment-unpack-order

Request inbound shipment unpacking and packaging disposal.

This API is used to request inbound shipment unpacking and packaging disposal.

Use --request flag to provide optional JSON payload fields.

```
equinix smarthands smarthands handle-smart-hand-shipment-unpack-order [flags]
```

**Options**

```
      --authorization string                                            authorization field
      --body-additional-properties string                               body-additional-properties (JSON)
      --body-attachments string                                         Use this to pass uploaded attachments. Attachments need to be uploaded using the attachments API. Maximum size of an attachment is 2MB with the following formats - bmp, jpg, jpeg, gif, png, tif, tiff, txt, doc, docx, xls, xlsx, ppt, pps, ppsx, pdf, and vsd. (JSON array)
      --body-contacts string                                            Use this array to pass ordering contact, notification contacts and technical contact. Only one ordering contact, technical contact is allowed. One or more notification contacts are allowed. Ordering and notification contacts are always registered customers with the customer portal. (JSON array)
      --body-customer-reference-number string                           You may use numbers and text in this field to enter reference information for your records. This will also appear in your reports and details. You may use this information to search for this content on the submitted requests page.
      --body-ibx-location-additional-properties string                  body-ibx-location-additional-properties (JSON)
      --body-ibx-location-cages string                                  body-ibx-location-cages (JSON array)
      --body-ibx-location-ibx string                                    body-ibx-location-ibx
      --body-purchase-order-additional-properties string                body-purchase-order-additional-properties (JSON)
      --body-purchase-order-number string                               Purchase Order Number
      --body-purchase-order-purchase-order-type string                  body-purchase-order-purchase-order-type
      --body-schedule-additional-properties string                      body-schedule-additional-properties (JSON)
      --body-schedule-requested-completion-date string                  body-schedule-requested-completion-date (JSON)
      --body-schedule-requested-start-date string                       body-schedule-requested-start-date (JSON)
      --body-schedule-schedule-type string                              body-schedule-schedule-type
      --body-service-details-additional-properties string               body-service-details-additional-properties (JSON)
      --body-service-details-copy-of-packing-slip-needed[=true|false]   Copy of Packaging Slip Needed?
      --body-service-details-discard-shipment-material[=true|false]     Discard Shipment Material?
      --body-service-details-inbound-shipment-order-number string       Inbound Shipment Order Number
      --body-service-details-scope-of-work string                       Enter any additional details that will help our technicians execute your request. You may also attach your scope of work as a document if you exceed the character limit in this field.
      --request string                                                  JSON payload for additional optional fields not exposed as flags
```

## smart-hand-types

All supported smart hands types API.

Smart Hands Types API provides all types of supported smart hands.

Use --request flag to provide optional JSON payload fields.

```
equinix smarthands smarthands smart-hand-types [flags]
```

**Options**

```
      --authorization string   authorization field
      --request string         JSON payload for additional optional fields not exposed as flags
```
