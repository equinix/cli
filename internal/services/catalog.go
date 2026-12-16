package services

import (
	"github.com/equinix/equinix-sdk-go/services/accesstokenv1"
	"github.com/equinix/equinix-sdk-go/services/accessv1"
	"github.com/equinix/equinix-sdk-go/services/assetsv1"
	"github.com/equinix/equinix-sdk-go/services/attachmentsv1"
	"github.com/equinix/equinix-sdk-go/services/basv2"
	"github.com/equinix/equinix-sdk-go/services/diloav1"
	"github.com/equinix/equinix-sdk-go/services/eiav2"
	"github.com/equinix/equinix-sdk-go/services/fabricv4"
	"github.com/equinix/equinix-sdk-go/services/getprojectsv2"
	"github.com/equinix/equinix-sdk-go/services/internetaccessv1"
	"github.com/equinix/equinix-sdk-go/services/internetaccessv2"
	"github.com/equinix/equinix-sdk-go/services/lookupv2"
	"github.com/equinix/equinix-sdk-go/services/networkedgev1"
	"github.com/equinix/equinix-sdk-go/services/orderhistoryv1"
	"github.com/equinix/equinix-sdk-go/services/ordersv2"
	"github.com/equinix/equinix-sdk-go/services/securecabinetv1"
	"github.com/equinix/equinix-sdk-go/services/shipmentsv1"
	"github.com/equinix/equinix-sdk-go/services/smarthandsv1"
	"github.com/equinix/equinix-sdk-go/services/smartviewv2"
	"github.com/equinix/equinix-sdk-go/services/stsv1"
	"github.com/equinix/equinix-sdk-go/services/stsv1alpha"
	"github.com/equinix/equinix-sdk-go/services/supportplansv2"
	"github.com/equinix/equinix-sdk-go/services/supportv2"
	"github.com/equinix/equinix-sdk-go/services/ticketsv2"
	"github.com/equinix/equinix-sdk-go/services/troubleticketv1"
	"github.com/equinix/equinix-sdk-go/services/unifiednotificationv2"
	"github.com/equinix/equinix-sdk-go/services/workvisitv1"
)

// All lists every service the CLI exposes, sorted by name. The sync-catalog
// command writes this file from the SDK; see DEVELOPMENT.md.
var All = []Service{
	define("accesstokenv1", accesstokenv1.NewConfiguration, accesstokenv1.NewAPIClient),
	define("accessv1", accessv1.NewConfiguration, accessv1.NewAPIClient),
	define("assetsv1", assetsv1.NewConfiguration, assetsv1.NewAPIClient),
	define("attachmentsv1", attachmentsv1.NewConfiguration, attachmentsv1.NewAPIClient),
	define("basv2", basv2.NewConfiguration, basv2.NewAPIClient),
	define("diloav1", diloav1.NewConfiguration, diloav1.NewAPIClient),
	define("eiav2", eiav2.NewConfiguration, eiav2.NewAPIClient),
	define("fabricv4", fabricv4.NewConfiguration, fabricv4.NewAPIClient),
	define("getprojectsv2", getprojectsv2.NewConfiguration, getprojectsv2.NewAPIClient),
	define("internetaccessv1", internetaccessv1.NewConfiguration, internetaccessv1.NewAPIClient),
	define("internetaccessv2", internetaccessv2.NewConfiguration, internetaccessv2.NewAPIClient),
	define("lookupv2", lookupv2.NewConfiguration, lookupv2.NewAPIClient),
	define("networkedgev1", networkedgev1.NewConfiguration, networkedgev1.NewAPIClient),
	define("orderhistoryv1", orderhistoryv1.NewConfiguration, orderhistoryv1.NewAPIClient),
	define("ordersv2", ordersv2.NewConfiguration, ordersv2.NewAPIClient),
	define("securecabinetv1", securecabinetv1.NewConfiguration, securecabinetv1.NewAPIClient),
	define("shipmentsv1", shipmentsv1.NewConfiguration, shipmentsv1.NewAPIClient),
	define("smarthandsv1", smarthandsv1.NewConfiguration, smarthandsv1.NewAPIClient),
	define("smartviewv2", smartviewv2.NewConfiguration, smartviewv2.NewAPIClient),
	define("stsv1", stsv1.NewConfiguration, stsv1.NewAPIClient),
	define("stsv1alpha", stsv1alpha.NewConfiguration, stsv1alpha.NewAPIClient),
	define("supportplansv2", supportplansv2.NewConfiguration, supportplansv2.NewAPIClient),
	define("supportv2", supportv2.NewConfiguration, supportv2.NewAPIClient),
	define("ticketsv2", ticketsv2.NewConfiguration, ticketsv2.NewAPIClient),
	define("troubleticketv1", troubleticketv1.NewConfiguration, troubleticketv1.NewAPIClient),
	define("unifiednotificationv2", unifiednotificationv2.NewConfiguration, unifiednotificationv2.NewAPIClient),
	define("workvisitv1", workvisitv1.NewConfiguration, workvisitv1.NewAPIClient),
}
