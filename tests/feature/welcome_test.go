package feature_test

import (
	"testing"

	"github.com/qalainau/asaka-demo/tests"
)

func TestTheAdminDashboardRenders(t *testing.T) {
	client := tests.New(t)

	client.Get("/").AssertOK().AssertInertia("Admin/Dashboard").AssertProp("panel_title", "Asaka")
}

func TestTheOrdersResourceRenders(t *testing.T) {
	client := tests.New(t)

	client.Get("/admin/orders").AssertOK().AssertInertia("Admin/ResourceIndex").AssertProp("panel_title", "Asaka")
}
