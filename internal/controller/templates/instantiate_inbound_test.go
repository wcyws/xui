package templates_test

import (
	"context"
	"database/sql"
	"encoding/json"
	"testing"

	"github.com/wcyws/xui/internal/controller/clients"
	"github.com/wcyws/xui/internal/controller/drafts"
	"github.com/wcyws/xui/internal/controller/templates"
	"github.com/wcyws/xui/internal/xraymodel/ir"
)

// These seams deliberately expose no identity or Binding writer.
type inboundTx struct{ tx *sql.Tx }

func (r inboundTx) WithTx(_ context.Context, fn func(*sql.Tx) error) error { return fn(r.tx) }

type inboundDrafts struct {
	t     *testing.T
	tx    *sql.Tx
	value drafts.Draft
	saves int
}

func (r *inboundDrafts) GetTx(_ context.Context, tx *sql.Tx, id string) (drafts.Draft, error) {
	if tx != r.tx || id != r.value.NodeID {
		r.t.Fatal("read outside target transaction")
	}
	return r.value, nil
}
func (r *inboundDrafts) SaveTx(_ context.Context, tx *sql.Tx, d drafts.Draft) (drafts.Draft, error) {
	if tx != r.tx {
		r.t.Fatal("save outside transaction")
	}
	r.saves++
	r.value = d
	return d, nil
}

type inboundBindings struct {
	t     *testing.T
	tx    *sql.Tx
	calls int
}

func (r *inboundBindings) ListBindingsByNodeTx(_ context.Context, tx *sql.Tx, id string) ([]clients.NodeClientBinding, error) {
	if tx != r.tx || id != "target" {
		r.t.Fatal("source members or other transaction read")
	}
	r.calls++
	return []clients.NodeClientBinding{{InboundIDs: []string{"inbound-2", "inbound-4", "inbound-2", ""}, Enabled: false}}, nil
}

type inboundDefinitions struct {
	templates.TemplateRepository
	t     *testing.T
	tx    *sql.Tx
	value templates.Template
	calls int
}

func (r *inboundDefinitions) GetTx(_ context.Context, tx *sql.Tx, id string) (templates.Template, error) {
	if tx != r.tx || id != "saved" {
		r.t.Fatal("wrong template transaction")
	}
	r.calls++
	return r.value, nil
}
func TestInboundInstantiationUsesOnlyTargetReaderAndOneSave(t *testing.T) {
	tx := new(sql.Tx)
	ctx := context.Background()
	snap := templates.InboundSnapshot{SchemaVersion: templates.InboundTemplateSchema, Type: "inbound", Version: 7, Inbound: drafts.InboundConfig{ID: "source", Protocol: "vless"}}
	payload, _ := json.Marshal(snap)
	defs := &inboundDefinitions{t: t, tx: tx, value: templates.Template{ID: "saved", Payload: payload}}
	dr := &inboundDrafts{t: t, tx: tx, value: drafts.Draft{NodeID: "target", Version: 10, Document: drafts.Document{Inbounds: []drafts.InboundConfig{{ID: "inbound-1", Tag: "existing", Port: 1000}}, Outbounds: []drafts.OutboundConfig{{OutboundConfig: ir.OutboundConfig{ID: "default", Tag: ""}}, {OutboundConfig: ir.OutboundConfig{ID: "default", Tag: ""}}}}}}
	bindings := &inboundBindings{t: t, tx: tx}
	service := templates.NewService(inboundTx{tx}, dr, defs, bindings)
	got, err := service.InstantiateTemplate(ctx, "saved", templates.InstantiateInput{Type: "inbound", TargetNodeID: "target", Tag: "new", Port: 2000, DefaultOutboundID: "default"})
	if err != nil {
		t.Fatal(err)
	}
	if got.InboundID != "inbound-3" || got.TemplateVersion != 7 || got.Draft.Version != 11 || dr.saves != 1 || bindings.calls != 1 || defs.calls != 1 {
		t.Fatalf("wrong atomic result %#v", got)
	}
	if len(got.Draft.Document.Outbounds) != 2 || got.Draft.Document.Inbounds[1].DefaultOutboundID != "default" {
		t.Fatal("default existence rule or other groups changed")
	}
}
