package feature_test

import (
	"testing"

	"github.com/qalainau/asaka-demo/admin"
	"github.com/qalainau/asaka-demo/tests"
	"github.com/qalainau/asaka/asaka/asakatest"
)

// The demo panel's forms hold their contract and match the live database schema:
// the definitions are valid, the server refuses what the screen refuses, and a
// field hidden from the visitor is not in the page's props.
func TestDemoPanelHoldsItsFormContract(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	customerID := seedCustomer(t, ctx, "Contract Co", "Aoi", "aoi@contract.test", "standard", 1)
	seedOrder(t, ctx, "ORD-CT-1", customerID, "Contract item", "pending", 100, "")

	asakatest.VerifyApp(t, admin.Demo, client)
}

// With writes on, VerifyApp also sends one valid create per form, expects actions
// not offered to be refused, runs every offered action once, and cleans up any
// *_contract.* test uploads automatically.
func TestDemoPanelHoldsItsFormContractWithWrites(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	customerID := seedCustomer(t, ctx, "Contract Co", "Aoi", "aoi@contract.test", "standard", 1)
	seedOrder(t, ctx, "ORD-CT-1", customerID, "Contract item", "pending", 100, "")

	asakatest.VerifyApp(t, admin.Demo, client, asakatest.ContractWrites(), asakatest.ContractActions())
}
