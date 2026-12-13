package feature_test

import (
	"testing"

	"github.com/qalainau/asaka-demo/tests"
)

// The Settings page shows Visible and Disabled on header actions: Freeze hides itself and
// brings Unfreeze, and Deploy Now stays on the page but is refused while deploys are frozen.
func TestSettingsPageFreezeHidesAndDisablesHeaderActions(t *testing.T) {
	client := tests.New(t)
	const page = "/admin/pages/settings"
	t.Cleanup(func() { client.Post(page+"/actions/unfreeze_deploys", nil) }) // the flag lives in the process

	client.Get(page).AssertOK().
		AssertProp("page.header_actions.0.name", "freeze_deploys").
		AssertProp("page.header_actions.1.name", "deploy_now").
		AssertProp("page.header_actions.1.disabled", false)
	client.Post(page+"/actions/unfreeze_deploys", nil).AssertNotFound()
	client.Post(page+"/actions/deploy_now", nil).AssertRedirect(page)

	client.Post(page+"/actions/freeze_deploys", nil).AssertRedirect(page)
	client.Get(page).AssertOK().
		AssertProp("page.header_actions.0.name", "unfreeze_deploys").
		AssertProp("page.header_actions.1.disabled", true)
	client.Post(page+"/actions/freeze_deploys", nil).AssertNotFound()
	client.Post(page+"/actions/deploy_now", nil).AssertForbidden()

	client.Post(page+"/actions/unfreeze_deploys", nil).AssertRedirect(page)
	client.Post(page+"/actions/deploy_now", nil).AssertRedirect(page)
}
