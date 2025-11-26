package service

import (
	"context"

	"github.com/it-lab2/backend/internal/config"
	"github.com/it-lab2/backend/internal/data/postgres"
	"github.com/it-lab2/backend/internal/service/api"
	"github.com/it-lab2/backend/internal/service/runners/sender"
	"github.com/it-lab2/backend/internal/service/runners/updater"
	"github.com/it-lab2/backend/internal/types"
)

type Service struct {
	api            api.API
	sepoliaSender  *sender.Service
	sepoliaUpdater *updater.Service
}

func New(cfg config.Config) *Service {
	return &Service{
		api: api.NewAPI(cfg),
		sepoliaSender: sender.New(&sender.Opts{
			Log:               cfg.Log(),
			PostsQ:            postgres.NewPostsQ(cfg.DB()),
			PostTransactionsQ: postgres.NewPostTransactionsQ(cfg.DB()),
			EvmChainConfig:    cfg.EvmChainConfig(types.SepoliaEVMChain),
		}),
		sepoliaUpdater: updater.New(&updater.Opts{
			Log:               cfg.Log(),
			PostsQ:            postgres.NewPostsQ(cfg.DB()),
			PostTransactionsQ: postgres.NewPostTransactionsQ(cfg.DB()),
			EvmChainConfig:    cfg.EvmChainConfig(types.SepoliaEVMChain),
		}),
	}
}

func (s *Service) Run(ctx context.Context) error {
	s.sepoliaSender.Run(ctx)
	s.sepoliaUpdater.Run(ctx)
	return s.api.Start()
}
