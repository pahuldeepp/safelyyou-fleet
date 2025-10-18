package models

import (
	"sync"
	"time"
)

// Device represents a monitoring device that sends heartbeats and stats.
type Device struct {
	ID          string
	Heartbeats  []time.Time
	UploadTimes []int64
	Mutex       sync.Mutex
}

// AddHeartbeat safely appends a heartbeat timestamp.
func (d *Device) AddHeartbeat(t time.Time) {
	d.Mutex.Lock()
	defer d.Mutex.Unlock()

	// Avoid duplicates if simulator sends multiple quickly
	if len(d.Heartbeats) == 0 || !d.Heartbeats[len(d.Heartbeats)-1].Equal(t) {
		d.Heartbeats = append(d.Heartbeats, t)
	}
}

// AddUploadTime safely appends an upload metric.
func (d *Device) AddUploadTime(_ time.Time, uploadTime int64) {
	d.Mutex.Lock()
	defer d.Mutex.Unlock()
	d.UploadTimes = append(d.UploadTimes, uploadTime)
}

// CalculateUptime computes uptime percentage based on heartbeats.
func (d *Device) CalculateUptime() float64 {
	d.Mutex.Lock()
	defer d.Mutex.Unlock()

	n := len(d.Heartbeats)
	if n < 2 {
		return 0.0
	}

	// Duration covered by heartbeats (minutes)
	durationMinutes := d.Heartbeats[n-1].Sub(d.Heartbeats[0]).Minutes()
	if durationMinutes <= 0 {
		return 100.0
	}

	// The simulator sends roughly one heartbeat per minute, so expected = durationMinutes
	expected := durationMinutes
	actual := float64(n)

	uptime := (actual / expected) * 100.0

	// Cap at 100%
	if uptime > 100 {
		uptime = 100.0
	}

	return uptime
}

// AverageUploadTime returns the average upload duration as time.Duration.
func (d *Device) AverageUploadTime() time.Duration {
	d.Mutex.Lock()
	defer d.Mutex.Unlock()

	if len(d.UploadTimes) == 0 {
		return 0
	}

	var sum int64
	for _, t := range d.UploadTimes {
		sum += t
	}

	avgNanos := sum / int64(len(d.UploadTimes)) // simulator gives nanoseconds
	return time.Duration(avgNanos)
}
