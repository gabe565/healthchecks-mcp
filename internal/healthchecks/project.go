package healthchecks

import (
	"context"
	"net/http"
)

// Integration is a notification method, which the API calls a channel.
type Integration struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	Kind string `json:"kind" jsonschema:"integration type, e.g. email or slack"`
}

// Badges are the badge URLs of a tag. Fields ending in 3 also report a late state.
type Badges struct {
	SVG      string `json:"svg"`
	SVG3     string `json:"svg3"`
	JSON     string `json:"json"`
	JSON3    string `json:"json3"`
	Shields  string `json:"shields"`
	Shields3 string `json:"shields3"`
}

func (c *Client) ListIntegrations(ctx context.Context) ([]Integration, error) {
	var out struct {
		Channels []Integration `json:"channels"`
	}
	_, err := c.do(ctx, http.MethodGet, "channels/", nil, nil, &out)
	return out.Channels, err
}

// ListBadges returns the badges of each tag. The "*" tag covers the whole project.
func (c *Client) ListBadges(ctx context.Context) (map[string]Badges, error) {
	var out struct {
		Badges map[string]Badges `json:"badges"`
	}
	_, err := c.do(ctx, http.MethodGet, "badges/", nil, nil, &out)
	return out.Badges, err
}

// CheckStatus returns an error if the instance is unreachable or can't query its database.
func (c *Client) CheckStatus(ctx context.Context) error {
	resp, err := c.send(ctx, http.MethodGet, "status/", nil, nil)
	if err != nil {
		return err
	}
	return resp.Body.Close()
}
