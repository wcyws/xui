package relay

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"sync"

	contracttask "github.com/wcyws/xui/internal/contracts/task"
	"github.com/wcyws/xui/internal/controller/deployment"
	"github.com/wcyws/xui/internal/controller/drafts"
	"github.com/wcyws/xui/internal/controller/tasks"
)

type Deployer struct {
	service    *Service
	clients    drafts.ClientReader
	push       *deployment.Service
	creator    *tasks.TaskCreator
	runner     *tasks.TaskRunner
	dispatcher *tasks.Dispatcher
	pending    sync.Map
}
type relayAdmission struct {
	landing, source deployment.DeploymentPlan
	sourceTask      contracttask.Task
}

func NewDeployer(service *Service, clients drafts.ClientReader, push *deployment.Service, creator *tasks.TaskCreator, runner *tasks.TaskRunner, dispatcher *tasks.Dispatcher) *Deployer {
	return &Deployer{service: service, clients: clients, push: push, creator: creator, runner: runner, dispatcher: dispatcher}
}

type boundReadTx struct{ tx *sql.Tx }

func (r boundReadTx) WithTx(_ context.Context, fn func(*sql.Tx) error) error { return fn(r.tx) }

// DeployRelayLink freezes the link and both saved ends under one same-DB
// transaction before creating immutable plans or accepting either Task.
func (d *Deployer) DeployRelayLink(ctx context.Context, id string) ([]contracttask.Task, error) {
	var selected View
	var landing, source drafts.FrozenCompilation
	err := d.service.tx.WithTx(ctx, func(tx *sql.Tx) error {
		link, err := d.service.links.GetTx(ctx, tx, id)
		if err != nil {
			return err
		}
		p, err := decodePayload(link)
		if err != nil {
			return err
		}
		selected = view(link, p)
		preview := drafts.NewPreviewService(boundReadTx{tx}, d.service.drafts, d.clients, d.service)
		landing, err = preview.CompileFrozen(ctx, link.LandingNodeID)
		if err != nil {
			return err
		}
		source, err = preview.CompileFrozen(ctx, link.SourceNodeID)
		return err
	})
	if err != nil {
		return nil, err
	}
	landingPlan, err := d.push.PrepareFrozenDeployment(ctx, landing)
	if err != nil {
		return nil, err
	}
	sourcePlan, err := d.push.PrepareFrozenDeployment(ctx, source)
	if err != nil {
		return nil, err
	}
	landingPlan.Relay = &deployment.RelayTaskRelation{LinkID: selected.ID, Version: selected.Version, Role: "landing"}
	sourcePlan.Relay = &deployment.RelayTaskRelation{LinkID: selected.ID, Version: selected.Version, Role: "source"}
	var sourceTask contracttask.Task
	accepted, err := d.dispatcher.Enqueue(func() (contracttask.Task, error) {
		var err error
		sourceTask, err = d.push.CreatePreparedTask(ctx, sourcePlan)
		if err != nil {
			return contracttask.Task{}, err
		}
		landingPlan.Relay.SourceTaskID = sourceTask.ID
		payload, err := json.Marshal(deployment.PushResult{RevisionID: landingPlan.Manifest.RevisionID, Outcome: "queued", Phase: "prepared", Relay: landingPlan.Relay})
		if err != nil {
			return contracttask.Task{}, errors.Join(err, d.push.CancelUnstartedPrepared(ctx, sourceTask.ID, sourcePlan, "relay.admission_failed"))
		}
		task, err := d.creator.CreateTask(ctx, deployment.RelayPushTaskKind, &selected.LandingNodeID, payload)
		if err != nil {
			return contracttask.Task{}, errors.Join(err, d.push.CancelUnstartedPrepared(ctx, sourceTask.ID, sourcePlan, "relay.admission_failed"))
		}
		d.pending.Store(task.ID, relayAdmission{landingPlan, sourcePlan, sourceTask})
		return task, nil
	})
	if err != nil {
		return nil, err
	}
	return []contracttask.Task{accepted, sourceTask}, nil
}
func (d *Deployer) HandleTask(ctx context.Context, task contracttask.Task) error {
	value, ok := d.pending.LoadAndDelete(task.ID)
	if !ok {
		return errors.New("prepared relay input is unavailable")
	}
	admission := value.(relayAdmission)
	if err := d.push.ExecutePrepared(ctx, task, admission.landing); err != nil {
		return errors.Join(err, d.push.CancelUnstartedPrepared(ctx, admission.sourceTask.ID, admission.source, "relay.landing_not_applied"))
	}
	// No child is queued behind this handler. The same original runner consumes
	// the prepared source synchronously; each Node keeps its own actual result.
	if _, err := d.runner.RunTask(ctx, admission.sourceTask.ID); err != nil {
		return d.push.CancelUnstartedPrepared(ctx, admission.sourceTask.ID, admission.source, "relay.source_not_started")
	}
	return nil
}
