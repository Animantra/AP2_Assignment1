package client

import (
	"context"
	"fmt"
	"net/http"
	"time"
)

type DoctorClient struct {
	baseURL string
	client  *http.Client
}

func NewDoctorClient(baseURL string) *DoctorClient {
	return &DoctorClient{
		baseURL: baseURL,
		client: &http.Client{
			Timeout: 5 * time.Second,
		},
	}
}

func (c *DoctorClient) CheckExists(ctx context.Context, doctorID string) (bool, error) {
	url := fmt.Sprintf("%s/doctors/%s", c.baseURL, doctorID)

	fmt.Println("Checking doctor at:", url)
	req, _ := http.NewRequestWithContext(ctx, "GET", url, nil)
	resp, err := c.client.Do(req)
	if err != nil {
		return false, err
	}
	defer resp.Body.Close()

	return resp.StatusCode == http.StatusOK, nil
}
