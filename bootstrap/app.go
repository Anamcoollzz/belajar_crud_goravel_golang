package bootstrap

import (
	"github.com/goravel/framework/foundation"

	"belajar_crud_api_golang/config"
)

func Boot() {
	app := foundation.NewApplication()

	// Bootstrap the application
	app.Boot()

	// Bootstrap the config.
	config.Boot()
}
