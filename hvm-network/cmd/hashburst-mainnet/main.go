package main

import (
	"context"
	"flag"
	"hashburst/internal/testnet"
	"log"
	"os"
	"os/signal"
	"syscall"
)

func main() { os.Exit(run()) }
func run() int {
	path := flag.String("config", "", "required mainnet configuration JSON")
	provision := flag.Bool("provision", false, "pin an existing prepared mainnet checkpoint; do not start")
	check := flag.Bool("check", false, "validate pinned state and keys; do not start")
	checkpointBootstrap := flag.Bool("checkpoint-bootstrap", false, "full verify/replay and stage a node-local v3 recovery checkpoint; do not start")
	checkpointInstall := flag.Bool("checkpoint-install", false, "full verify/replay, verify staged v3 recovery checkpoint and atomically install it; do not start")
	flag.Parse()
	adminModes := 0
	for _, enabled := range []bool{*provision, *check, *checkpointBootstrap, *checkpointInstall} {
		if enabled {
			adminModes++
		}
	}
	if *path == "" || adminModes > 1 {
		log.Print("--config required; provision/check exclusive")
		return 2
	}
	c, e := testnet.Load(*path)
	if e != nil {
		log.Printf("config: %v", e)
		return 1
	}
	if c.Network != "mainnet" {
		log.Print("mainnet executable refuses another network")
		return 1
	}
	var s *testnet.State
	if *checkpointBootstrap {
		s, e = testnet.PrepareRecoveryCheckpointBootstrap(c)
	} else if *provision || *check || *checkpointInstall {
		s, e = testnet.Prepare(c, *provision)
	} else {
		s, e = testnet.PrepareRuntime(c)
	}
	if e != nil {
		log.Printf("state: %v", e)
		return 1
	}
	defer s.Close()
	if *checkpointBootstrap {
		stage := s.Chain.RecoveryCheckpointV3StagePath()
		verified, e := s.Chain.VerifyStagedRecoveryCheckpointV3(stage)
		if e != nil {
			log.Printf("checkpoint bootstrap verify: %v", e)
			return 1
		}
		log.Printf("HVM_CHECKPOINT_V3_STAGED height=%d version=%d slot=%d", verified.Height, verified.Version, verified.Slot)
		return 0
	}
	if *checkpointInstall {
		stage := s.Chain.RecoveryCheckpointV3StagePath()
		verified, e := s.Chain.VerifyStagedRecoveryCheckpointV3(stage)
		if e != nil {
			log.Printf("checkpoint staged verify: %v", e)
			return 1
		}
		installed, e := s.Chain.InstallStagedRecoveryCheckpointV3(stage)
		if e != nil {
			log.Printf("checkpoint install: %v", e)
			return 1
		}
		if installed.Height != verified.Height || installed.Version != verified.Version || installed.Slot != verified.Slot {
			log.Print("checkpoint install metadata mismatch")
			return 1
		}
		log.Printf("HVM_CHECKPOINT_V3_INSTALLED height=%d version=%d slot=%d", installed.Height, installed.Version, installed.Slot)
		return 0
	}
	if *provision || *check {
		log.Printf("MAINNET_STATE_OK digest=%s height=%d", c.Pin(), s.Chain.Height())
		return 0
	}
	ctx, cancel := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer cancel()
	if e = testnet.Run(ctx, s); e != nil {
		log.Printf("runtime: %v", e)
		return 1
	}
	return 0
}
