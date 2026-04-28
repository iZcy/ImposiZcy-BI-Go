package client

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"

	"github.com/iZcy/imposizcy-bi-go/endpoints"
	"github.com/iZcy/imposizcy-bi-go/models"
)

type Config struct {
	BaseURL    string
	AuthToken  string
	GetToken   func() (string, error)
	HTTPClient *http.Client
	Headers    map[string]string
}

type ImposiZcyClient struct {
	baseURL    string
	token      string
	getToken   func() (string, error)
	httpClient *http.Client
	headers    map[string]string
}

func New(cfg Config) *ImposiZcyClient {
	httpClient := cfg.HTTPClient
	if httpClient == nil {
		httpClient = http.DefaultClient
	}
	return &ImposiZcyClient{
		baseURL:    cfg.BaseURL,
		token:      cfg.AuthToken,
		getToken:   cfg.GetToken,
		httpClient: httpClient,
		headers:    cfg.Headers,
	}
}

func (c *ImposiZcyClient) doRequest(ctx context.Context, method, path string, body interface{}) (*http.Response, error) {
	var bodyReader io.Reader
	if body != nil {
		data, err := json.Marshal(body)
		if err != nil {
			return nil, fmt.Errorf("marshal body: %w", err)
		}
		bodyReader = bytes.NewReader(data)
	}

	req, err := http.NewRequestWithContext(ctx, method, c.baseURL+path, bodyReader)
	if err != nil {
		return nil, fmt.Errorf("create request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")

	token := c.token
	if c.getToken != nil {
		if t, err := c.getToken(); err == nil && t != "" {
			token = t
		}
	}
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}

	for k, v := range c.headers {
		req.Header.Set(k, v)
	}

	return c.httpClient.Do(req)
}

func (c *ImposiZcyClient) decodeResponse(resp *http.Response, v interface{}) error {
	defer resp.Body.Close()
	if resp.StatusCode >= 400 {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("API error %d: %s", resp.StatusCode, string(body))
	}
	return json.NewDecoder(resp.Body).Decode(v)
}

func (c *ImposiZcyClient) ListTemplates(ctx context.Context) ([]models.PrintTemplate, error) {
	resp, err := c.doRequest(ctx, http.MethodGet, endpoints.ListTemplates, nil)
	if err != nil {
		return nil, err
	}
	var templates []models.PrintTemplate
	return templates, c.decodeResponse(resp, &templates)
}

func (c *ImposiZcyClient) GetTemplate(ctx context.Context, id string) (*models.PrintTemplate, error) {
	resp, err := c.doRequest(ctx, http.MethodGet, fmt.Sprintf(endpoints.GetTemplate, id), nil)
	if err != nil {
		return nil, err
	}
	var tmpl models.PrintTemplate
	return &tmpl, c.decodeResponse(resp, &tmpl)
}

func (c *ImposiZcyClient) CreateTemplate(ctx context.Context, req models.CreateTemplateRequest) (*models.PrintTemplate, error) {
	resp, err := c.doRequest(ctx, http.MethodPost, endpoints.CreateTemplate, req)
	if err != nil {
		return nil, err
	}
	var tmpl models.PrintTemplate
	return &tmpl, c.decodeResponse(resp, &tmpl)
}

func (c *ImposiZcyClient) RenderSync(ctx context.Context, req models.RenderRequest) (*models.RenderJob, error) {
	resp, err := c.doRequest(ctx, http.MethodPost, endpoints.RenderSync, req)
	if err != nil {
		return nil, err
	}
	var job models.RenderJob
	return &job, c.decodeResponse(resp, &job)
}

func (c *ImposiZcyClient) GetRenderJob(ctx context.Context, id string) (*models.RenderJob, error) {
	resp, err := c.doRequest(ctx, http.MethodGet, fmt.Sprintf(endpoints.GetRenderJob, id), nil)
	if err != nil {
		return nil, err
	}
	var job models.RenderJob
	return &job, c.decodeResponse(resp, &job)
}

func (c *ImposiZcyClient) GetImage(ctx context.Context, id string) (*models.ImageOutput, error) {
	resp, err := c.doRequest(ctx, http.MethodGet, fmt.Sprintf(endpoints.GetImage, id), nil)
	if err != nil {
		return nil, err
	}
	var img models.ImageOutput
	return &img, c.decodeResponse(resp, &img)
}
