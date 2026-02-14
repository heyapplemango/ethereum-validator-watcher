package main

import (
	"context"
	"errors"
	"os"
	"os/signal"
	"syscall"

	bc "github.com/a41-official/ethereum-watcher/beaconchainclient"
	bn "github.com/a41-official/ethereum-watcher/beaconnodeclient"
	"github.com/a41-official/ethereum-watcher/chainwatcher"
	"github.com/a41-official/ethereum-watcher/committee"
	"github.com/a41-official/ethereum-watcher/core"
	gh "github.com/a41-official/ethereum-watcher/githubclient"
	"github.com/a41-official/ethereum-watcher/key"
	"github.com/a41-official/ethereum-watcher/slot"
	"github.com/a41-official/ethereum-watcher/watcher"
	"github.com/prometheus/client_golang/prometheus"
	log "github.com/sirupsen/logrus"
)

func main() {
	logger := log.New()

	cfg, err := core.LoadConfig()
	if err != nil {
		logger.WithError(err).Fatal("unable to load configuration")
	}
	logger.Info("configuration loaded")

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	serverErrCh := make(chan error, 1)
	go func() {
		serverErrCh <- core.ListenAndServe(ctx, cfg, logger)
	}()

	beaconchainClient := bc.NewBeaconChainBaseClient(cfg.BeaconChainEndpoint, logger)
	beaconchainClient.SetAuthorizationToken(cfg.BeaconChainAPIKey)

	beaconnodeClient := bn.NewBeaconNodeBaseClient(cfg.BeaconNodeEndpoint, logger)
	githubClient := gh.NewGitHubClient(cfg.GitHubAccessToken, cfg.GitHubKeyConfigs, logger)

	keyService := key.NewValidatorKeyService(logger, beaconnodeClient, githubClient)
	slotService := slot.NewSlotService(beaconchainClient, beaconnodeClient, logger)
	committeeService := committee.NewCommitteeService(beaconnodeClient, logger)
	chainWatcher := chainwatcher.NewChainWatcher(slotService, committeeService, logger)
	ethereumWatcher := watcher.NewWatcher(keyService, chainWatcher, prometheus.DefaultRegisterer, logger, cfg.Network)

	watchErrCh := make(chan error, 1)
	go func() {
		watchErrCh <- ethereumWatcher.Watch(ctx)
	}()

	select {
	case err := <-watchErrCh:
		if err != nil && !errors.Is(err, context.Canceled) {
			logger.WithError(err).Fatal("watcher exited with error")
		}
	case err := <-serverErrCh:
		if err != nil && !errors.Is(err, context.Canceled) {
			logger.WithError(err).Fatal("http server exited with error")
		}
	case <-ctx.Done():
	}

	logger.Info("shutdown complete")
}
