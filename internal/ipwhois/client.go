package ipwhois

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"
)

const defaultEndpoint = "https://ipwho.is"

// Report contains only the fields displayed by the bot. Missing API fields stay empty.
type Report struct {
	IP           string
	City         string
	Region       string
	Country      string
	Location     string
	Timezone     string
	Organization string
	ASN          string
	Domain       string
}

type Client struct {
	httpClient *http.Client
	baseURL    string
}

func NewClient(httpClient *http.Client) *Client {
	return NewClientWithBaseURL(httpClient, defaultEndpoint)
}

// NewClientWithBaseURL is intended for local, controlled test servers.
func NewClientWithBaseURL(httpClient *http.Client, baseURL string) *Client {
	return &Client{httpClient: httpClient, baseURL: strings.TrimRight(baseURL, "/")}
}

// Lookup requests public IP metadata from ipwho.is. The caller supplies a context with a timeout.
func (client *Client) Lookup(ctx context.Context, ip string) (Report, error) {
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, client.baseURL+"/"+url.PathEscape(ip), nil)
	if err != nil {
		return Report{}, fmt.Errorf("створення HTTP-запиту: %w", err)
	}
	request.Header.Set("User-Agent", "telegram-ip-analyzer-go/1.0")

	response, err := client.httpClient.Do(request)
	if err != nil {
		return Report{}, fmt.Errorf("HTTP-запит до ipwho.is: %w", err)
	}
	defer response.Body.Close()

	if response.StatusCode != http.StatusOK {
		return Report{}, fmt.Errorf("ipwho.is повернув статус %d", response.StatusCode)
	}

	var payload struct {
		Success   bool    `json:"success"`
		Message   string  `json:"message"`
		IP        string  `json:"ip"`
		City      string  `json:"city"`
		Region    string  `json:"region"`
		Country   string  `json:"country"`
		Latitude  float64 `json:"latitude"`
		Longitude float64 `json:"longitude"`
		Timezone  struct {
			ID string `json:"id"`
		} `json:"timezone"`
		Connection struct {
			ASN    json.Number `json:"asn"`
			Org    string      `json:"org"`
			Domain string      `json:"domain"`
		} `json:"connection"`
	}
	if err := json.NewDecoder(response.Body).Decode(&payload); err != nil {
		return Report{}, fmt.Errorf("JSON-відповідь ipwho.is: %w", err)
	}
	if !payload.Success {
		return Report{}, fmt.Errorf("ipwho.is: %s", firstNonEmpty(payload.Message, "дані недоступні"))
	}

	return Report{
		IP:           firstNonEmpty(payload.IP, ip),
		City:         payload.City,
		Region:       payload.Region,
		Country:      payload.Country,
		Location:     coordinates(payload.Latitude, payload.Longitude),
		Timezone:     payload.Timezone.ID,
		Organization: payload.Connection.Org,
		ASN:          payload.Connection.ASN.String(),
		Domain:       payload.Connection.Domain,
	}, nil
}

func coordinates(latitude, longitude float64) string {
	if latitude == 0 && longitude == 0 {
		return ""
	}
	return strconv.FormatFloat(latitude, 'f', -1, 64) + ", " + strconv.FormatFloat(longitude, 'f', -1, 64)
}

func firstNonEmpty(values ...string) string {
	for _, value := range values {
		if strings.TrimSpace(value) != "" {
			return value
		}
	}
	return ""
}
