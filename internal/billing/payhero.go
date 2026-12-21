package billing

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"time"
)

type PayHeroClient struct {
	BaseURL    string
	BasicToken string
	ChannelID  int
	HTTPClient *http.Client
}

func NewPayHeroClient(baseURL, basicToken string, channelID int) *PayHeroClient {
	if baseURL == "" {
		baseURL = "https://backend.payhero.co.ke"
	}
	return &PayHeroClient{
		BaseURL:    baseURL,
		BasicToken: basicToken,
		ChannelID:  channelID,
		HTTPClient: &http.Client{Timeout: 15 * time.Second},
	}
}

func (c *PayHeroClient) Charge(ctx context.Context, req ChargeRequest) (ChargeResponse, error) {
	payload := map[string]any{
		"amount":             req.AmountKES,
		"phone_number":       req.Phone,
		"channel_id":         c.ChannelID,
		"provider":           "m-pesa",
		"external_reference": req.ExternalReference,
		"callback_url":       req.CallbackURL,
	}
	body, err := json.Marshal(payload)
	if err != nil {
		return ChargeResponse{}, err
	}
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, c.BaseURL+"/api/v2/payments", bytes.NewReader(body))
	if err != nil {
		return ChargeResponse{}, err
	}
	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("Authorization", "Basic "+c.BasicToken)

	resp, err := c.HTTPClient.Do(httpReq)
	if err != nil {
		return ChargeResponse{}, err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 400 {
		return ChargeResponse{}, fmt.Errorf("payhero charge failed: status %d", resp.StatusCode)
	}

	var out struct {
		Reference         string `json:"reference"`
		CheckoutRequestID string `json:"CheckoutRequestID"`
		Status            string `json:"status"`
	}
	_ = json.NewDecoder(resp.Body).Decode(&out)
	if out.Status == "" {
		out.Status = "QUEUED"
	}
	return ChargeResponse{
		ProviderReference: out.Reference,
		CheckoutRequestID: out.CheckoutRequestID,
		Status:            out.Status,
	}, nil
}

func (c *PayHeroClient) Status(ctx context.Context, reference string) (StatusResponse, error) {
	u := c.BaseURL + "/api/v2/transaction-status?reference=" + url.QueryEscape(reference)
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return StatusResponse{}, err
	}
	httpReq.Header.Set("Authorization", "Basic "+c.BasicToken)

	resp, err := c.HTTPClient.Do(httpReq)
	if err != nil {
		return StatusResponse{}, err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 400 {
		return StatusResponse{}, fmt.Errorf("payhero status failed: status %d", resp.StatusCode)
	}

	var out struct {
		Status       string `json:"status"`
		MpesaReceipt string `json:"mpesa_receipt_number"`
	}
	_ = json.NewDecoder(resp.Body).Decode(&out)
	return StatusResponse{
		Status:       out.Status,
		MPesaReceipt: out.MpesaReceipt,
	}, nil
}
