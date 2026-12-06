// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// relay wires the platform's half of a query only a worker can run: each
// project's registry asks through it, and workers collect from it.

package boot

import (
	"github.com/gsoultan/cronos/internal/adapter/api"
	"github.com/gsoultan/cronos/internal/adapter/driver/registry"
	sqlstore "github.com/gsoultan/cronos/internal/adapter/store/sql"
	"github.com/gsoultan/cronos/internal/app/fleet"
	"github.com/gsoultan/cronos/internal/core/definition"
	"github.com/gsoultan/cronos/internal/platform/config"
)

// relayOf is the platform's relay, or nil: without a records store there are
// no workers, and a worker's own process is asked rather than asking.
func relayOf(cfg config.Server, records *sqlstore.Store) *fleet.Relay {
	if records == nil || cfg.Worker != "" || cfg.ViewOnly {
		return nil
	}
	return fleet.NewRelay(records, fleet.New(records))
}

// jobsOf serves the relay to workers. An interface holding nil, not a nil
// pointer, where there is none, so the routes are left unregistered.
func jobsOf(relay *fleet.Relay) api.Relayer {
	if relay == nil {
		return nil
	}
	return relay
}

/*
reaching is how one project's registry answers a source that names a worker.

On a worker, a source naming this worker is opened here and any other is
unavailable. On the platform, each is asked of its worker, as the project the
runtime answers for at the moment of asking.
*/
func reaching(cfg config.Server, relay *fleet.Relay, rt *runtime) registry.Option {
	if cfg.Worker != "" || relay == nil {
		return registry.Reaching(cfg.Worker, nil)
	}
	return registry.Reaching("", func(def definition.DataSource) registry.Remote {
		return relayed{relay: relay, project: rt.serving, source: def.Name, worker: def.Worker}
	})
}
