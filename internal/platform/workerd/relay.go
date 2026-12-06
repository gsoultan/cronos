// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// relay collects the platform's queries for sources only this worker reaches,
// has the organization's process run each, and sends the answer back.

package workerd

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/gsoultan/cronos/internal/core/worker"
)

/*
The platform cannot reach a database on Mulford's network; this worker can. So
the worker asks the platform, on the connection it already dials out on,
whether there is anything to run, runs it in Mulford's process — which holds
the source's connection and password — and posts the rows back. No port is
opened on this machine and none on Mulford's.
*/
func (w *Worker) relay(ctx context.Context) {
	wait := time.Second
	for ctx.Err() == nil {
		jobs, err := w.link.Jobs(ctx)
		if err != nil {
			if ctx.Err() == nil {
				w.log.Debug("could not collect relayed queries", "err", err)
			}
			select {
			case <-ctx.Done():
			case <-time.After(wait):
			}
			wait = min(wait*2, 30*time.Second)
			continue
		}
		wait = time.Second
		for _, job := range jobs {
			go w.answer(ctx, job)
		}
	}
}

// answer runs one job and sends its answer, a failure included: an asker
// told why is better than one left waiting a minute and a half.
func (w *Worker) answer(ctx context.Context, job worker.Job) {
	answer, err := w.ask(ctx, job)
	if err != nil {
		answer = worker.Answer{Error: err.Error()}
	}
	if err := w.link.Finish(ctx, job.ID, answer); err != nil {
		w.log.Error("could not send a relayed answer", "job", job.ID, "err", err)
	}
}

func (w *Worker) ask(ctx context.Context, job worker.Job) (worker.Answer, error) {
	kid := w.kid(job.Org)
	if kid == nil {
		return worker.Answer{}, fmt.Errorf("this worker is not serving %s yet", job.Org)
	}
	body, err := json.Marshal(job)
	if err != nil {
		return worker.Answer{}, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, "http://"+kid.relay+"/run", bytes.NewReader(body))
	if err != nil {
		return worker.Answer{}, err
	}
	req.Header.Set("Cronos-Relay-Token", kid.token)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return worker.Answer{}, fmt.Errorf("%s's process did not answer: %w", job.Org, err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		msg, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<10))
		return worker.Answer{}, fmt.Errorf("%s's process answered %d: %s", job.Org, resp.StatusCode, msg)
	}
	var answer worker.Answer
	err = json.NewDecoder(resp.Body).Decode(&answer)
	return answer, err
}
