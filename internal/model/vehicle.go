package model

import "time"

type Vehicle struct {
	ID             string     `json:"id"`
	Source         string     `json:"source"`
	Kind           string     `json:"kind"`
	Label          string     `json:"label"`
	Lat            float64    `json:"lat"`
	Lon            float64    `json:"lon"`
	SpeedKmh       *float64   `json:"speedKmh"`
	TrackDeg       *float64   `json:"trackDeg"`
	AltitudeFt     *float64   `json:"altitudeFt,omitempty"`
	AltitudeSource string     `json:"altitudeSource,omitempty"`
	OnGround       bool       `json:"onGround,omitempty"`
	RouteID        string     `json:"routeId,omitempty"`
	RouteName      string     `json:"routeName,omitempty"`
	Destination    string     `json:"destination,omitempty"`
	StopStatus     string     `json:"stopStatus,omitempty"`
	ObservedAt     *time.Time `json:"observedAt,omitempty"`
}

type SourceStatus struct {
	Source      string     `json:"source"`
	LastSuccess *time.Time `json:"lastSuccess"`
	NextFetch   *time.Time `json:"nextFetch"`
	Error       string     `json:"error,omitempty"`
	Warning     string     `json:"warning,omitempty"`
}
