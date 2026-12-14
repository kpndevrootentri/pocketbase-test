package main

import (
	"errors"
	"log"
	"os"

	"github.com/pocketbase/pocketbase"
	"github.com/pocketbase/pocketbase/core"
	"github.com/pocketbase/pocketbase/models"
)

func main() {
	// The platform runs ./server with no arguments: serve on its port and keep data on the persistent /data volume.
	if len(os.Args) == 1 {
		os.Args = append(os.Args, "serve", "--http=0.0.0.0:8080")
	}
	app := pocketbase.NewWithConfig(pocketbase.Config{DefaultDataDir: "/data/pb_data"})

	// v0.22 lets the first visitor to /_/ claim the admin account, so create it from env before serving.
	app.OnBeforeServe().Add(func(e *core.ServeEvent) error {
		total, err := e.App.Dao().TotalAdmins()
		if err != nil || total > 0 {
			return err
		}
		email, pass := os.Getenv("PB_ADMIN_EMAIL"), os.Getenv("PB_ADMIN_PASSWORD")
		if email == "" || pass == "" {
			return errors.New("no admin yet: set PB_ADMIN_EMAIL and PB_ADMIN_PASSWORD")
		}
		admin := &models.Admin{Email: email}
		if err := admin.SetPassword(pass); err != nil {
			return err
		}
		return e.App.Dao().SaveAdmin(admin)
	})

	if err := app.Start(); err != nil {
		log.Fatal(err)
	}
}
