package purge_test

import (
	"context"
	"errors"
	"testing"

	"github.com/lacsar712/cryovac/internal/purge"
	"github.com/lacsar712/cryovac/internal/model"
)

func TestEnsureDeliveryStarvedWrap(t *testing.T) {
	p := purge.NewPlant(800, 5, 45)
	p.RegisterOutlet(purge.OutletState{ID: "o1", InventoryM3: 10, HeadM: 15, Online: true})
	svc := purge.NewService("dam-1", p)
	_, err := svc.EnsureDelivery(context.Background(), model.PurgeRequest{OutletID: "o1", FlowCMS: 50, HeadM: 15})
	if err == nil {
		t.Fatal("expected starved")
	}
	if !errors.Is(err, purge.ErrPurgeStarved) {
		t.Fatalf("wrap lost sentinel: %v", err)
	}
}

func TestDeliverHonorsCancel(t *testing.T) {
	p := purge.NewPlant(800, 5, 45)
	p.RegisterOutlet(purge.OutletState{ID: "o1", InventoryM3: 2000, HeadM: 15, Online: true})
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, err := p.Deliver(ctx, model.PurgeRequest{OutletID: "o1", FlowCMS: 5, HeadM: 15})
	if err == nil {
		t.Fatal("expected cancel")
	}
}
