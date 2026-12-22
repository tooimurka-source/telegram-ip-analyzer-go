package telegram

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

type Client struct {
	baseURL    string
	httpClient *http.Client
}

type User struct {
	ID int64 `json:"id"`
}

type Chat struct {
	ID int64 `json:"id"`
}

type Message struct {
	Chat Chat   `json:"chat"`
	From User   `json:"from"`
	Text string `json:"text"`
}

type Update struct {
	ID      int64    `json:"update_id"`
	Message *Message `json:"message"`
}

type apiResponse[T any] struct {
	OK          bool   `json:"ok"`
	Description string `json:"description"`
	Result      T      `json:"result"`
}

func NewClient(token string, httpClient *http.Client) *Client {
	return NewClientWithBaseURL("https://api.telegram.org/bot"+token, httpClient)
}

// NewClientWithBaseURL creates a client for a local Telegram API test transport.
func NewClientWithBaseURL(baseURL string, httpClient *http.Client) *Client {
	return &Client{baseURL: strings.TrimRight(baseURL, "/"), httpClient: httpClient}
}

func (client *Client) GetUpdates(parent context.Context, offset int64, timeoutSeconds int) ([]Update, error) {
	ctx, cancel := context.WithTimeout(parent, time.Duration(timeoutSeconds+5)*time.Second)
	defer cancel()

	query := url.Values{}
	query.Set("offset", strconv.FormatInt(offset, 10))
	query.Set("timeout", strconv.Itoa(timeoutSeconds))
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, client.baseURL+"/getUpdates?"+query.Encode(), nil)
	if err != nil {
		return nil, err
	}

	var response apiResponse[[]Update]
	if err := client.do(request, &response); err != nil {
		return nil, err
	}
	if !response.OK {
		return nil, fmt.Errorf("Telegram API: %s", response.Description)
	}
	return response.Result, nil
}

func (client *Client) SendMessage(ctx context.Context, chatID int64, text string) error {
	form := url.Values{}
	form.Set("chat_id", strconv.FormatInt(chatID, 10))
	form.Set("text", text)
	request, err := http.NewRequestWithContext(ctx, http.MethodPost, client.baseURL+"/sendMessage", strings.NewReader(form.Encode()))
	if err != nil {
		return err
	}
	request.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	var response apiResponse[json.RawMessage]
	if err := client.do(request, &response); err != nil {
		return err
	}
	if !response.OK {
		return fmt.Errorf("Telegram API: %s", response.Description)
	}
	return nil
}

func (client *Client) do(request *http.Request, target any) error {
	response, err := client.httpClient.Do(request)
	if err != nil {
		return err
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return fmt.Errorf("Telegram API повернув статус %d", response.StatusCode)
	}
	return json.NewDecoder(response.Body).Decode(target)
}
