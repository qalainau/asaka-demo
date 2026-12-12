package feature_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/qalainau/asaka-demo/admin"
	"github.com/qalainau/asaka-demo/tests"
	"github.com/qalainau/asaka/asaka"
	"github.com/qalainau/asaka/asaka/asakatest"
)

// The demo panel's forms hold their contract: the definitions are valid, the server refuses what the
// screen refuses, and a field hidden from the visitor is not in the page's props.
func TestDemoPanelHoldsItsFormContract(t *testing.T) {
	// The panel is built when the package loads, so the manifest is turned on here, not by ASAKA_CONTRACT.
	admin.Demo.WithContract(asaka.ContractConfig{Enabled: true, FormScenarios: true})
	t.Cleanup(func() { admin.Demo.WithContract(asaka.ContractConfig{}) })
	client := tests.New(t)
	ctx := client.Context()
	customerID := seedCustomer(t, ctx, "Contract Co", "Aoi", "aoi@contract.test", "standard", 1)
	seedOrder(t, ctx, "ORD-CT-1", customerID, "Contract item", "pending", 100, "")

	serve := func(req *http.Request) *httptest.ResponseRecorder {
		res := client.Do(req)
		rec := httptest.NewRecorder()
		for k, v := range res.Header {
			rec.Header()[k] = v
		}
		rec.WriteHeader(res.Status)
		rec.WriteString(res.Body)
		return rec
	}

	asakatest.CheckContract(t, admin.Demo, serve)
}

// With writes on, the check also sends one valid create per form, expects actions not offered to be
// refused, and runs every offered action once.
func TestDemoPanelHoldsItsFormContractWithWrites(t *testing.T) {
	admin.Demo.WithContract(asaka.ContractConfig{Enabled: true, FormScenarios: true})
	t.Cleanup(func() { admin.Demo.WithContract(asaka.ContractConfig{}) })
	client := tests.New(t).WithoutRedirects() // the check reads the redirect itself
	ctx := client.Context()
	customerID := seedCustomer(t, ctx, "Contract Co", "Aoi", "aoi@contract.test", "standard", 1)
	seedOrder(t, ctx, "ORD-CT-1", customerID, "Contract item", "pending", 100, "")

	serve := func(req *http.Request) *httptest.ResponseRecorder {
		res := client.Do(req)
		rec := httptest.NewRecorder()
		for k, v := range res.Header {
			rec.Header()[k] = v
		}
		rec.WriteHeader(res.Status)
		rec.WriteString(res.Body)
		return rec
	}

	asakatest.CheckContract(t, admin.Demo, serve, asakatest.ContractWrites(), asakatest.ContractActions())
}
