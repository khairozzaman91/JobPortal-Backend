package service

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
)

type SSLCommerzGateway struct {
	StoreID       string
	StoreKey      string
	InitURL       string
	ValidationURL string
}

func NewSSLCommerzGateway(
	storeID string,
	storeKey string,
	initURL string,
	validationURL string,
) PaymentGateway {
	return &SSLCommerzGateway{
		StoreID:       storeID,
		StoreKey:      storeKey,
		InitURL:       initURL,
		ValidationURL: validationURL,
	}
}

type sslCommerzResponse struct {
	Status         string `json:"status"`
	SessionKey     string `json:"sessionkey"`
	GatewayPageURL string `json:"GatewayPageURL"`
}

type sslCommerzValidationResponse struct {
	Status       string `json:"status"`
	APIConnect   string `json:"APIConnect"`
	ValidatedOn  string `json:"validated_on"`
	ValID        string `json:"val_id"`
	TranDate     string `json:"tran_date"`
	TranID       string `json:"tran_id"`
	Amount       string `json:"amount"`
	CurrencyType string `json:"currency_type"`
	Currency     string `json:"currency"`
}

// InitializePayment initializes a payment session
// with SSLCommerz.
func (g *SSLCommerzGateway) InitializePayment(
	req PaymentRequest,
) (*PaymentResponse, error) {

	data := url.Values{}

	data.Set("store_id", g.StoreID)
	data.Set("store_passwd", g.StoreKey)

	data.Set(
		"total_amount",
		fmt.Sprintf("%.2f", req.Amount),
	)

	data.Set("currency", req.Currency)
	data.Set("tran_id", req.TransactionID)

	// Payment callbacks
	data.Set(
		"success_url",
		"http://localhost:8080/payments/success",
	)

	data.Set(
		"fail_url",
		"http://localhost:8080/payments/fail",
	)

	data.Set(
		"cancel_url",
		"http://localhost:8080/payments/cancel",
	)

	data.Set(
		"ipn_url",
		"http://localhost:8080/payments/ipn",
	)

	// Customer information
	data.Set(
		"cus_name",
		"Job Portal User",
	)

	data.Set(
		"cus_email",
		"customer@example.com",
	)

	data.Set(
		"cus_add1",
		"Dhaka",
	)

	data.Set(
		"cus_city",
		"Dhaka",
	)

	data.Set(
		"cus_country",
		"Bangladesh",
	)

	// Product information
	data.Set(
		"shipping_method",
		"NO",
	)

	data.Set(
		"product_name",
		"Job Portal Subscription",
	)

	data.Set(
		"product_category",
		"Subscription",
	)

	data.Set(
		"product_profile",
		"general",
	)

	// Create HTTP request
	httpReq, err := http.NewRequest(
		http.MethodPost,
		g.InitURL,
		bytes.NewBufferString(data.Encode()),
	)
	if err != nil {
		return nil, err
	}

	httpReq.Header.Set(
		"Content-Type",
		"application/x-www-form-urlencoded",
	)

	// Send request
	client := &http.Client{}

	resp, err := client.Do(httpReq)
	if err != nil {
		return nil, err
	}

	defer resp.Body.Close()

	// Check HTTP status
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf(
			"sslcommerz returned status %d",
			resp.StatusCode,
		)
	}

	// Decode response
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	fmt.Println("SSLCOMMERZ RESPONSE:", string(body))

	var result sslCommerzResponse

	if err := json.Unmarshal(body, &result); err != nil {
		return nil, err
	}

	// Check gateway response
	if result.Status != "SUCCESS" {
		return nil, fmt.Errorf(
			"sslcommerz payment initialization failed: %s",
			result.Status,
		)
	}

	if result.GatewayPageURL == "" {
		return nil, fmt.Errorf(
			"payment gateway URL not returned",
		)
	}

	return &PaymentResponse{
		PaymentURL:    result.GatewayPageURL,
		TransactionID: req.TransactionID,
	}, nil
}

// VerifyPayment verifies a payment using
// SSLCommerz validation API.
func (g *SSLCommerzGateway) VerifyPayment(
	valID string,
) (*PaymentVerificationResponse, error) {

	if valID == "" {
		return nil, fmt.Errorf(
			"validation ID is required",
		)
	}

	params := url.Values{}

	params.Set(
		"val_id",
		valID,
	)

	params.Set(
		"store_id",
		g.StoreID,
	)

	params.Set(
		"store_passwd",
		g.StoreKey,
	)

	params.Set(
		"format",
		"json",
	)

	validateURL := g.ValidationURL +
		"?" +
		params.Encode()

	// Create request
	req, err := http.NewRequest(
		http.MethodGet,
		validateURL,
		nil,
	)
	if err != nil {
		return nil, err
	}

	// Send request
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}

	defer resp.Body.Close()

	// Check HTTP status
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf(
			"sslcommerz validation returned status %d",
			resp.StatusCode,
		)
	}

	// Decode validation response
	var result sslCommerzValidationResponse

	if err := json.NewDecoder(
		resp.Body,
	).Decode(&result); err != nil {
		return nil, err
	}

	// Validate payment status
	if result.Status != "VALID" &&
		result.Status != "VALIDATED" {

		return nil, fmt.Errorf(
			"invalid payment status: %s",
			result.Status,
		)
	}

	// Convert amount
	amount, err := strconv.ParseFloat(
		result.Amount,
		64,
	)
	if err != nil {
		return nil, fmt.Errorf(
			"invalid payment amount: %s",
			result.Amount,
		)
	}

	return &PaymentVerificationResponse{
		Status:        result.Status,
		TransactionID: result.TranID,
		Amount:        amount,
		Currency:      result.Currency,
		ValidationID:  result.ValID,
	}, nil
}
