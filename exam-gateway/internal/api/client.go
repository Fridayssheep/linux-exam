package api

import (
	"errors"
	"fmt"
	"time"

	"github.com/go-resty/resty/v2"
)

type Response[T any] struct {
	Code    int64  `json:"code"`
	Message string `json:"message"`
	Data    T      `json:"data"`
}

func (r Response[T]) Err() error {
	if r.Code == 0 {
		return nil
	}
	return errors.New(r.Message)
}

type Container struct {
	ID          int64  `json:"id"`
	ContainerID string `json:"container_id"`
	DockerName  string `json:"docker_name"`
	Tier        string `json:"tier"`
	Status      string `json:"status"`
}

type Login struct {
	UserID           int64       `json:"user_id"`
	Username         string      `json:"username"`
	TotalScore       int         `json:"total_score"`
	BasicScore       int         `json:"basic_score"`
	AdvancedScore    int         `json:"advanced_score"`
	BasicCompleted   bool        `json:"basic_completed"`
	AdvancedUnlocked bool        `json:"advanced_unlocked"`
	Containers       []Container `json:"containers"`
}

type Client struct {
	base   string
	secret string
	http   *resty.Client
}

func New(base, secret string) *Client {
	return &Client{base: base, secret: secret, http: resty.New().SetTimeout(50 * time.Second)}
}

func (c *Client) Lookup(username string) (bool, error) {
	var resp Response[struct {
		Exists bool `json:"exists"`
	}]
	_, err := c.http.R().SetHeader("Authorization", "Bearer "+c.secret).
		SetBody(map[string]string{"username": username}).SetResult(&resp).Post(c.base + "/api/gateway/lookup")
	if err != nil {
		return false, err
	}
	return resp.Data.Exists, resp.Err()
}

func (c *Client) Register(username, passcode string) error {
	var resp Response[map[string]any]
	_, err := c.http.R().SetHeader("Authorization", "Bearer "+c.secret).
		SetBody(map[string]string{"username": username, "passcode": passcode}).SetResult(&resp).Post(c.base + "/api/gateway/register")
	if err != nil {
		return err
	}
	return resp.Err()
}

func (c *Client) Login(username, passcode string) (*Login, error) {
	var resp Response[Login]
	_, err := c.http.R().SetHeader("Authorization", "Bearer "+c.secret).
		SetBody(map[string]string{"username": username, "passcode": passcode}).SetResult(&resp).Post(c.base + "/api/gateway/login")
	if err != nil {
		return nil, err
	}
	if err := resp.Err(); err != nil {
		return nil, err
	}
	return &resp.Data, nil
}

func (c *Client) Ensure(userID int64, tier string) (*Container, error) {
	var resp Response[Container]
	_, err := c.http.R().SetHeader("Authorization", "Bearer "+c.secret).
		SetBody(map[string]any{"user_id": userID, "tier": tier}).SetResult(&resp).Post(c.base + "/api/gateway/ensure-container")
	if err != nil {
		return nil, err
	}
	if err := resp.Err(); err != nil {
		return nil, err
	}
	return &resp.Data, nil
}

func (c *Client) Session(userID int64, ctn *Container, action string) {
	_, _ = c.http.R().SetHeader("Authorization", "Bearer "+c.secret).
		SetBody(map[string]any{"user_id": userID, "container_id": ctn.ContainerID, "action": action}).
		Post(c.base + "/api/gateway/session")
}

func (c *Client) String() string {
	return fmt.Sprintf("api=%s", c.base)
}
