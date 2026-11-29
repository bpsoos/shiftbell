package app

import (
	"context"
	"fmt"
	"strconv"
	"time"

	"github.com/bpsoos/shiftbell/internal/appcfg"
	accountsendpoint "github.com/bpsoos/shiftbell/internal/endpoint/accounts"
	choresendpoint "github.com/bpsoos/shiftbell/internal/endpoint/chores"
	choretemplatesendpoint "github.com/bpsoos/shiftbell/internal/endpoint/choretemplates"
	"github.com/bpsoos/shiftbell/internal/endpoint/home"
	profilesendpoint "github.com/bpsoos/shiftbell/internal/endpoint/profiles"
	schedulesendpoint "github.com/bpsoos/shiftbell/internal/endpoint/schedules"
	"github.com/bpsoos/shiftbell/internal/logging"
	chorespersistence "github.com/bpsoos/shiftbell/internal/persistence/chores"
	choretemplatespersistence "github.com/bpsoos/shiftbell/internal/persistence/choretemplates"
	profilespersistence "github.com/bpsoos/shiftbell/internal/persistence/profiles"
	schedulespersistence "github.com/bpsoos/shiftbell/internal/persistence/schedules"
	"github.com/bpsoos/shiftbell/internal/routing"
	choresservice "github.com/bpsoos/shiftbell/internal/service/chores"
	choretemplatesservice "github.com/bpsoos/shiftbell/internal/service/choretemplates"
	"github.com/bpsoos/shiftbell/internal/service/normalization"
	profilesservice "github.com/bpsoos/shiftbell/internal/service/profiles"
	schedulesservice "github.com/bpsoos/shiftbell/internal/service/schedules"
	accountsview "github.com/bpsoos/shiftbell/internal/view/accounts"
	choresview "github.com/bpsoos/shiftbell/internal/view/chores"
	choretemplatesview "github.com/bpsoos/shiftbell/internal/view/choretemplates"
	profilesview "github.com/bpsoos/shiftbell/internal/view/profiles"
	schedulesview "github.com/bpsoos/shiftbell/internal/view/schedules"
	"github.com/jmoiron/sqlx"
	"github.com/labstack/echo/v5"
	"github.com/labstack/echo/v5/middleware"
)

func Serve(appConfig *appcfg.AppCfg, db *sqlx.DB) error {
	var hasAccount bool
	if err := db.Get(&hasAccount, `SELECT EXISTS(SELECT 1 FROM accounts)`); err != nil {
		return fmt.Errorf("check account presence: %w", err)
	}
	var accountHandler routing.AccountHandler
	if hasAccount {
		accountHandler = accountsendpoint.NewHandler(&accountsendpoint.HandlerDeps{
			Service: NewAccountService(db),
			View:    accountsview.Templater{},
		})
	}
	choreTemplatePersister := choretemplatespersistence.NewChoreTemplatePersister(
		&choretemplatespersistence.PersisterDeps{
			Db: db,
		},
	)

	normalizer := normalization.New(normalization.Config{
		NameLimit:        200,
		DescriptionLimit: 2000,
		SearchLimit:      200,
	})
	choreTemplateService := choretemplatesservice.NewService(
		&choretemplatesservice.Deps{
			Persister:  choreTemplatePersister,
			Normalizer: normalizer,
			Now:        time.Now,
		},
		&choretemplatesservice.Config{},
	)
	profileService := profilesservice.NewService(&profilesservice.Deps{
		Persister: profilespersistence.NewPersister(
			&profilespersistence.Deps{Db: db},
			&profilespersistence.Config{MaxProfiles: 50},
		),
		Normalizer: normalizer,
	})
	if err := profileService.Initialize(
		context.Background(),
		appConfig.InitialProfileName,
	); err != nil {
		return fmt.Errorf("initialize profiles: %w", err)
	}
	choreTemplatesTemplater := choretemplatesview.NewTemplater(
		choretemplatesview.Config{
			AppTimezone:       appConfig.AppTimezone,
			ProfilesUIEnabled: appConfig.ProfilesUIEnabled,
		},
	)
	choreTemplatesHandler := choretemplatesendpoint.NewHandler(
		&choretemplatesendpoint.HandlerDeps{
			Service: choreTemplateService,
			View:    choreTemplatesTemplater,
		},
	)

	choresPersister := chorespersistence.NewPersister(
		&chorespersistence.PersisterDeps{Db: db},
	)
	choresTemplater := choresview.NewTemplater(choresview.Config{
		AppTimezone:       appConfig.AppTimezone,
		Now:               time.Now,
		ProfilesUIEnabled: appConfig.ProfilesUIEnabled,
	})
	choresService := choresservice.NewService(
		&choresservice.Deps{
			Persister:  choresPersister,
			Normalizer: normalizer,
			Now:        time.Now,
		},
		&choresservice.Config{AppTimezone: appConfig.AppTimezone},
	)
	choresHandler := choresendpoint.NewHandler(&choresendpoint.HandlerDeps{
		ProfileService:       profileService,
		ProfilesUIEnabled:    appConfig.ProfilesUIEnabled,
		View:                 choresTemplater,
		Service:              choresService,
		ChoreTemplateService: choreTemplateService,
	})

	router := routing.NewRouter(&routing.RouterDeps{
		AccountHandler: accountHandler,
		ProfileHandler: profilesendpoint.NewHandler(
			&profilesendpoint.HandlerDeps{
				Service: profileService,
				View: profilesview.NewTemplater(
					profilesview.Config{
						AppTimezone:       appConfig.AppTimezone,
						ProfilesUIEnabled: appConfig.ProfilesUIEnabled,
					},
				),
			},
			&profilesendpoint.HandlerConfig{
				UIEnabled: appConfig.ProfilesUIEnabled,
			},
		),
		ScheduleHandler: schedulesendpoint.NewHandler(&schedulesendpoint.HandlerDeps{
			View: schedulesview.NewTemplater(
				schedulesview.Config{
					AppTimezone:       appConfig.AppTimezone,
					ProfilesUIEnabled: appConfig.ProfilesUIEnabled,
				},
			),
			Service: schedulesservice.NewService(
				&schedulesservice.Deps{
					Persister: schedulespersistence.NewPersister(
						&schedulespersistence.PersisterDeps{Db: db},
					),
					Normalizer: normalizer,
					Now:        time.Now,
				},
				&schedulesservice.Config{},
			),
		}),
		HomeHandler:          home.NewHandler(),
		ChoreHandler:         choresHandler,
		ChoreTemplateHandler: choreTemplatesHandler,
	})
	e := echo.New()
	e.Logger = logging.Default()
	e.Use(middleware.RequestLogger())

	if err := router.Setup(e); err != nil {
		return err
	}

	return e.Start("0.0.0.0:" + strconv.Itoa(appConfig.AppPort))
}
