package billing

import (
	"context"
	"sync"
)

type FakeProvider struct {
	mu      sync.Mutex
	records map[string]StatusResponse
}

func NewFakeProvider() *FakeProvider {
	return &FakeProvider{records: make(map[string]StatusResponse)}
}

func (p *FakeProvider) Charge(_ context.Context, req ChargeRequest) (ChargeResponse, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.records[req.ExternalReference] = StatusResponse{Status: "QUEUED"}
	return ChargeResponse{
		ProviderReference: "fake-" + req.ExternalReference,
		CheckoutRequestID: "ws_co_" + req.ExternalReference,
		Status:            "QUEUED",
	}, nil
}

func (p *FakeProvider) Status(_ context.Context, reference string) (StatusResponse, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if rec, ok := p.records[reference]; ok {
		return rec, nil
	}
	return StatusResponse{Status: "FAILED", FailureReason: "unknown_reference"}, nil
}

func (p *FakeProvider) SetStatus(reference string, status StatusResponse) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.records[reference] = status
}
