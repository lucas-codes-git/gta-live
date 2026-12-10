package adsb

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/lucas-codes-git/gta-live/internal/feed"
)

type Client struct {
	httpClient *http.Client
}

type Aircraft struct {
	Hex          string          `json:"hex"`
	CallSign     string          `json:"flight"`
	Lat          *float64        `json:"lat"`
	Lon          *float64        `json:"lon"`
	SpeedKnots   *float64        `json:"gs"`
	Track        *float64        `json:"track"`
	AltitudeBaro json.RawMessage `json:"alt_baro"`
	AltitudeGeom *float64        `json:"alt_geom"`
	SeenPos      *float64        `json:"seen_pos"`
	SampledAt    *time.Time      `json:"-"`
}

type response struct {
	Aircraft []Aircraft `json:"ac"`
	Now      *float64   `json:"now"`
}

func AdsbClient() *Client {
	return &Client{
		httpClient: &http.Client{
			Timeout: 10 * time.Second,
		},
	}
}

func (c *Client) Fetch(ctx context.Context) ([]Aircraft, error) {
	url := "https://api.adsb.lol/v2/point/43.6777/-79.6248/60" // 60 nautical miles from pearson airport (roughly all of the GTA)

	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		return nil,
			fmt.Errorf("building aircraft request: %w", err)
	}

	req.Header.Set("User-Agent", "gta-live-hackathon/0.1")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil,
			fmt.Errorf("requesting aircraft data: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("requesting aircraft data: %w", feed.NewHTTPError(resp))
	}

	body, err := io.ReadAll(io.LimitReader(resp.Body, 4<<20+1))
	if err != nil {
		return nil, fmt.Errorf("reading aircraft response: %w", err)
	}
	if len(body) > 4<<20 {
		return nil, fmt.Errorf("reading aircraft response: exceeded 4 MiB limit")
	}
	var data response
	if err := json.Unmarshal(body, &data); err != nil {
		return nil, fmt.Errorf("decoding aircraft data: %w", err)
	}
	if data.Aircraft == nil {
		return nil, fmt.Errorf("decoding aircraft data: missing aircraft array")
	}
	if data.Now != nil {
		if !finite(*data.Now) || *data.Now < 0 || *data.Now > 253402300799000 {
			return nil, fmt.Errorf("decoding aircraft data: invalid feed timestamp")
		}
		sampled := time.UnixMilli(int64(*data.Now)).UTC()
		for i := range data.Aircraft {
			data.Aircraft[i].SampledAt = &sampled
		}
	}

	return data.Aircraft, nil
}
