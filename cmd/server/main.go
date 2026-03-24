package main

import (
	"context"

	"github.com/Today-Asked/Fulfill-Backend/internal/infra"
	"github.com/Today-Asked/Fulfill-Backend/internal/lib"
	identitydelivery "github.com/Today-Asked/Fulfill-Backend/internal/modules/identity/delivery"
	identityrepository "github.com/Today-Asked/Fulfill-Backend/internal/modules/identity/repository"
	identityusecase "github.com/Today-Asked/Fulfill-Backend/internal/modules/identity/usecase"
	"go.uber.org/fx"
)

func main() {
	fx.New(
		fx.Provide(
			infra.NewEnv,
			infra.NewLogger,
			infra.NewDatabase,
			infra.NewHTTPServer,
			identityrepository.NewPostgresRepository,
			identityusecase.NewRegisterUseCase,
			identitydelivery.NewHTTPHandler,
		),
		fx.Invoke(
			func(lc fx.Lifecycle, db lib.Database, srv lib.HTTPServer, handler *identitydelivery.HTTPHandler) {
				handler.RegisterRoutes(srv.GetRouter())
				lc.Append(fx.Hook{
					OnStart: func(ctx context.Context) error {
						if err := db.Start(ctx); err != nil {
							return err
						}
						return srv.Start(ctx)
					},
					OnStop: func(ctx context.Context) error {
						if err := srv.Stop(ctx); err != nil {
							return err
						}
						return db.Stop(ctx)
					},
				})
			},
		),
	).Run()
}
