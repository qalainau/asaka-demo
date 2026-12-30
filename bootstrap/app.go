package bootstrap

import (
	"os"

	laravel "go.laravel.com"
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/db/postgres"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"github.com/qalainau/asaka/asaka"

	"github.com/qalainau/asaka-demo/admin"
	"github.com/qalainau/asaka-demo/commands"
	"github.com/qalainau/asaka-demo/database/migrations"
	"github.com/qalainau/asaka-demo/database/schema"
	"github.com/qalainau/asaka-demo/database/seeders"
	"github.com/qalainau/asaka-demo/jobs"
	"github.com/qalainau/asaka-demo/listeners"
	"github.com/qalainau/asaka-demo/models"
	"github.com/qalainau/asaka-demo/resources"
	"github.com/qalainau/asaka-demo/routes"
	"github.com/qalainau/asaka-demo/services"
)

func Options() laravel.Options {
	return laravel.Options{
		Routes: laravel.Routes{
			Web:      routes.Web,
			API:      routes.API,
			Channels: routes.Channels,
			Health:   "/up",
		},
		Middleware: func(m *laravel.Middleware, cfg *config.Config) {
			m.Web.Append(auth.Session[models.User]{})

			m.Web.Append(inertia.Middleware{
				Share:     share,
				ErrorPage: "Error",
			})
		},
		Views: resources.Views,

		Drivers:    []db.Driver{postgres.Driver},
		Migrations: migrations.All,
		Schema:     schema.Dumps,
		Seeders:    seeders.All,

		Commands:  commands.All,
		Schedule:  commands.Schedule,
		Listeners: listeners.All,
		Jobs:      jobs.All,

		Packages: []laravel.Package{asaka.Package(admin.Demo)},

		Services: laravel.BuildServices(services.New),
	}
}

func share(r *web.Request) (inertia.Props, error) {
	cfg := config.From(r)
	gaID := ""
	if cfg.App.Env == "production" {
		gaID = os.Getenv("GA_MEASUREMENT_ID")
	}
	return inertia.Props{
		"name":   cfg.App.Name,
		"status": r.Session().Get("status"),
		"ga_id":  gaID,
	}, nil
}
