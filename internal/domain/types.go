package domain

import (
	"errors"
	"fmt"
	"sort"
	"time"
)

var (
	ErrProfileNotFound  = errors.New("calibration profile not found")
	ErrIncompleteLabels = errors.New("reading does not include required labels")
	ErrLeaseActive      = errors.New("evaluation lease is already active")
	ErrInvalidReading   = errors.New("reading value must be finite")
)

type Profile struct {
	ID             string
	Channel        string
	Baseline       float64
	Tolerance      float64
	RequiredLabels []string
	Revision       int
}

func (p Profile) Clone() Profile {
	p.RequiredLabels = CloneStrings(p.RequiredLabels)
	return p
}

type Reading struct {
	ID         string
	Channel    string
	Value      float64
	Labels     []string
	CapturedAt time.Time
}

func (r Reading) Clone() Reading {
	r.Labels = CloneStrings(r.Labels)
	return r
}

type Normalized struct {
	ReadingID string
	Channel   string
	Delta     float64
	Ratio     float64
	Labels    []string
}

func (n Normalized) Clone() Normalized {
	n.Labels = CloneStrings(n.Labels)
	return n
}

type Verdict string

const (
	VerdictAccepted Verdict = "accepted"
	VerdictDrift    Verdict = "drift"
)

type Result struct {
	ReadingID       string
	ProfileID       string
	ProfileRevision int
	Verdict         Verdict
	Delta           float64
	Ratio           float64
	Labels          []string
}

func (r Result) Clone() Result {
	r.Labels = CloneStrings(r.Labels)
	return r
}

// CloneStrings 返回一份独立的字符串切片副本，避免调用方复用底层数组时污染历史数据
func CloneStrings(values []string) []string {
	if values == nil {
		return nil
	}
	clone := make([]string, len(values))
	copy(clone, values)
	return clone
}

func HasAllLabels(actual, required []string) bool {
	if len(required) == 0 {
		return true
	}
	seen := make(map[string]struct{}, len(actual))
	for _, label := range actual {
		seen[label] = struct{}{}
	}
	for _, label := range required {
		if _, ok := seen[label]; !ok {
			return false
		}
	}
	return true
}

func SortedLabels(values []string) []string {
	copy := CloneStrings(values)
	sort.Strings(copy)
	return copy
}

func ValidateReading(reading Reading) error {
	if reading.ID == "" || reading.Channel == "" {
		return fmt.Errorf("reading identity: %w", ErrInvalidReading)
	}
	if reading.Value != reading.Value || reading.Value > 1e308 || reading.Value < -1e308 {
		return fmt.Errorf("reading value: %w", ErrInvalidReading)
	}
	return nil
}
