package backend

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"local_printer/internal/model"
)

type Client struct {
	httpClient   *http.Client
	baseURL      string
	token        string
	tenantMode   string
	tenantHeader string
	tenantKey    string
}

func NewClient(baseURL, token, tenantMode, tenantHeader, tenantKey string) *Client {
	return &Client{
		httpClient: &http.Client{Timeout: 10 * time.Second},
		baseURL:    strings.TrimRight(baseURL, "/"),
		token:      token,
		tenantMode: tenantMode,
		tenantHeader: tenantHeader,
		tenantKey:  tenantKey,
	}
}

func (c *Client) FetchProductStationRoutes(ctx context.Context) ([]model.ProductStationRoute, error) {
	if c.baseURL == "" {
		return nil, fmt.Errorf("backend base url is empty")
	}
	endpoint, err := c.resolveURL("/v1/product-station-routes")
	if err != nil {
		return nil, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, err
	}
	c.setHeaders(req)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 400 {
		body, _ := io.ReadAll(io.LimitReader(resp.Body, 2048))
		return nil, fmt.Errorf("routes status %d: %s", resp.StatusCode, string(body))
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	routes, err := decodeRoutes(body)
	if err != nil {
		return nil, err
	}
	return routes, nil
}

func (c *Client) FetchPrinterDevices(ctx context.Context) ([]model.PrinterDevice, error) {
	if c.baseURL == "" {
		return nil, fmt.Errorf("backend base url is empty")
	}
	endpoint, err := c.resolveURL("/v1/printer-devices")
	if err != nil {
		return nil, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, err
	}
	c.setHeaders(req)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 400 {
		body, _ := io.ReadAll(io.LimitReader(resp.Body, 2048))
		return nil, fmt.Errorf("printers status %d: %s", resp.StatusCode, string(body))
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	printers, err := decodePrinters(body)
	if err != nil {
		return nil, err
	}
	return printers, nil
}

func (c *Client) setHeaders(req *http.Request) {
	if c.token != "" {
		req.Header.Set("Authorization", "Bearer "+c.token)
	}
	if c.tenantMode == "header" && c.tenantHeader != "" && c.tenantKey != "" {
		req.Header.Set(c.tenantHeader, c.tenantKey)
	}
}

func (c *Client) resolveURL(path string) (string, error) {
	parsed, err := url.Parse(c.baseURL)
	if err != nil {
		return "", err
	}
	if c.tenantMode == "subdomain" && c.tenantKey != "" {
		hostParts := strings.Split(parsed.Hostname(), ".")
		if len(hostParts) >= 2 && hostParts[0] != c.tenantKey {
			hostParts = append([]string{c.tenantKey}, hostParts[1:]...)
			if parsed.Port() == "" {
				parsed.Host = strings.Join(hostParts, ".")
			} else {
				parsed.Host = strings.Join(hostParts, ".") + ":" + parsed.Port()
			}
		}
	}
	parsed.Path = strings.TrimRight(parsed.Path, "/") + path
	return parsed.String(), nil
}

func decodeRoutes(body []byte) ([]model.ProductStationRoute, error) {
	var direct []model.ProductStationRoute
	err1 := json.Unmarshal(body, &direct)
	if err1 == nil {
		return direct, nil
	}
	var wrapped struct {
		Data []model.ProductStationRoute `json:"data"`
	}
	err2 := json.Unmarshal(body, &wrapped)
	if err2 == nil && wrapped.Data != nil {
		return wrapped.Data, nil
	}
	var doubleWrapped struct {
		Data struct {
			Data []model.ProductStationRoute `json:"data"`
		} `json:"data"`
	}
	err3 := json.Unmarshal(body, &doubleWrapped)
	if err3 == nil && doubleWrapped.Data.Data != nil {
		return doubleWrapped.Data.Data, nil
	}
	// Maybe it's not wrapped in 'data' but the actual API response root is already the paginator
	var rootPaginator struct {
		Data []model.ProductStationRoute `json:"data"`
	}
	err4 := json.Unmarshal(body, &rootPaginator)
	if err4 == nil && rootPaginator.Data != nil {
		return rootPaginator.Data, nil
	}
	return nil, fmt.Errorf("invalid routes payload: directErr=%v wrappedErr=%v doubleWrappedErr=%v", err1, err2, err3)
}

func decodePrinters(body []byte) ([]model.PrinterDevice, error) {
	var direct []model.PrinterDevice
	err1 := json.Unmarshal(body, &direct)
	if err1 == nil {
		return direct, nil
	}
	var wrapped struct {
		Data []model.PrinterDevice `json:"data"`
	}
	err2 := json.Unmarshal(body, &wrapped)
	if err2 == nil && wrapped.Data != nil {
		return wrapped.Data, nil
	}
	var doubleWrapped struct {
		Data struct {
			Data []model.PrinterDevice `json:"data"`
		} `json:"data"`
	}
	err3 := json.Unmarshal(body, &doubleWrapped)
	if err3 == nil && doubleWrapped.Data.Data != nil {
		return doubleWrapped.Data.Data, nil
	}
	var rootPaginator struct {
		Data []model.PrinterDevice `json:"data"`
	}
	err4 := json.Unmarshal(body, &rootPaginator)
	if err4 == nil && rootPaginator.Data != nil {
		return rootPaginator.Data, nil
	}
	return nil, fmt.Errorf("invalid printers payload: directErr=%v wrappedErr=%v doubleWrappedErr=%v", err1, err2, err3)
}
