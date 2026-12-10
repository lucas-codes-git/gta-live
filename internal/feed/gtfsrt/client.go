package gtfsrt

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/MobilityData/gtfs-realtime-bindings/golang/gtfs"
	"github.com/lucas-codes-git/gta-live/internal/feed"
	"google.golang.org/protobuf/proto"
)

type Client struct {
	httpClient     *http.Client
	scheduleClient *http.Client
	name           string
	vehicleURL     string
	scheduleURL    string
}

func NewClient(name, vehicleURL, scheduleURL string) *Client {
	return &Client{
		httpClient: &http.Client{
			Timeout: 10 * time.Second,
		},
		scheduleClient: &http.Client{Timeout: 90 * time.Second},
		name:           name, vehicleURL: vehicleURL, scheduleURL: scheduleURL,
	}
}

func (c *Client) Fetch(ctx context.Context) (*gtfs.FeedMessage, error) {
	req, err := http.NewRequestWithContext(
		ctx,
		http.MethodGet,
		c.vehicleURL,
		nil,
	)
	if err != nil {
		return nil, fmt.Errorf("building %s request: %w", c.name, err)
	}

	req.Header.Set("User-Agent", "gta-live-hackathon/0.1")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("requesting %s data: %w", c.name, err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("requesting %s data: %w", c.name, feed.NewHTTPError(resp))
	}

	body, err := io.ReadAll(io.LimitReader(resp.Body, 4<<20+1))
	if err != nil {
		return nil, fmt.Errorf("reading %s response: %w", c.name, err)
	}
	if len(body) > 4<<20 {
		return nil, fmt.Errorf("reading %s response: exceeded 4 MiB limit", c.name)
	}

	var data gtfs.FeedMessage
	if err := proto.Unmarshal(body, &data); err != nil {
		return nil, fmt.Errorf("decoding %s data: %w", c.name, err)
	}
	if data.GetHeader().GetIncrementality() != gtfs.FeedHeader_FULL_DATASET {
		return nil, fmt.Errorf("decoding %s data: differential snapshots are not supported", c.name)
	}

	return &data, nil
}
