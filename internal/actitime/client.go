package actitime

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"berichtsheft-generator/internal/retry"
)

var ErrUnauthorized = fmt.Errorf("actiTIME: invalid credentials")

type statusError struct {
	path   string
	status string
	code   int
}

func (e *statusError) Error() string {
	return fmt.Sprintf("actiTIME %s: unexpected status %s", e.path, e.status)
}

type transportError struct {
	path string
	err  error
}

func (e *transportError) Error() string {
	return fmt.Sprintf("actiTIME request %s: %v", e.path, e.err)
}

func (e *transportError) Unwrap() error { return e.err }

type Client struct {
	baseURL  string
	username string
	password string
	http     *http.Client
	attempts int
	backoff  time.Duration
	log      *slog.Logger
}

func New(baseURL, username, password string, attempts int, backoff time.Duration) *Client {
	return &Client{
		baseURL:  strings.TrimRight(baseURL, "/"),
		username: username,
		password: password,
		http:     &http.Client{Timeout: 30 * time.Second},
		attempts: attempts,
		backoff:  backoff,
		log:      slog.With("component", "actitime"),
	}
}

func (c *Client) get(ctx context.Context, path string, query url.Values, out any) error {
	u := c.baseURL + path
	if len(query) > 0 {
		u += "?" + query.Encode()
	}

	return retry.Do(ctx, c.attempts, c.backoff, retryableHTTP, func() error {
		return c.do(ctx, u, path, out)
	})
}

func (c *Client) do(ctx context.Context, u, path string, out any) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return err
	}
	req.SetBasicAuth(c.username, c.password)
	req.Header.Set("Accept", "application/json; charset=UTF-8")

	c.log.Debug("actiTIME request", "method", http.MethodGet, "path", path)
	start := time.Now()

	resp, err := c.http.Do(req)
	if err != nil {
		c.log.Warn("actiTIME request failed", "path", path, "err", err)
		return &transportError{path: path, err: err}
	}
	defer resp.Body.Close()

	c.log.Debug("actiTIME response", "path", path, "status", resp.StatusCode, "duration", time.Since(start))

	if resp.StatusCode == http.StatusUnauthorized {
		return ErrUnauthorized
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return &statusError{path: path, status: resp.Status, code: resp.StatusCode}
	}

	if err := json.NewDecoder(resp.Body).Decode(out); err != nil {
		return fmt.Errorf("actiTIME %s: decode response: %w", path, err)
	}
	return nil
}

func retryableHTTP(err error) bool {
	if errors.Is(err, ErrUnauthorized) {
		return false
	}
	var se *statusError
	if errors.As(err, &se) {
		return se.code == http.StatusTooManyRequests || se.code >= 500
	}
	var te *transportError
	if errors.As(err, &te) {
		return true
	}
	return false
}

func (c *Client) FetchUser(ctx context.Context, username string) (*User, error) {
	q := url.Values{}
	q.Set("offset", "0")
	q.Set("limit", "1000")
	q.Set("username", username)
	q.Set("includeReferenced", "departments")

	var raw json.RawMessage
	if err := c.get(ctx, "/users", q, &raw); err != nil {
		return nil, err
	}

	var env errorEnvelope
	if err := json.Unmarshal(raw, &env); err == nil && env.Key == "api.error.user_not_authorized" {
		return nil, ErrUnauthorized
	}

	var r usersResponse
	if err := json.Unmarshal(raw, &r); err != nil {
		return nil, fmt.Errorf("actiTIME /users: decode: %w", err)
	}
	if len(r.Items) == 0 {
		return nil, fmt.Errorf("actiTIME /users: no user found for %q", username)
	}

	item := r.Items[0]
	department := ""
	if d, ok := r.Departments[strconv.Itoa(item.DepartmentID)]; ok {
		department = d.Name
	}

	return &User{
		ID:         item.ID,
		FullName:   strings.TrimSpace(item.FirstName + " " + item.LastName),
		Department: department,
	}, nil
}

func (c *Client) FetchTimetrack(ctx context.Context, userID int, dateFrom, dateTo string) ([]TimetrackDay, error) {
	q := url.Values{}
	q.Set("userIds", strconv.Itoa(userID))
	q.Set("dateFrom", dateFrom)
	q.Set("dateTo", dateTo)
	q.Set("stopAfter", "1000")
	q.Set("includeReferenced", "comments,departments")

	var r timetrackResponse
	if err := c.get(ctx, "/timetrack", q, &r); err != nil {
		return nil, err
	}
	c.log.Debug("fetched timetrack", "user", userID, "from", dateFrom, "to", dateTo, "days", len(r.Data))
	return r.Data, nil
}

func (c *Client) FetchLeavetime(ctx context.Context, userID int, dateFrom, dateTo string) (*Leavetime, error) {
	q := url.Values{}
	q.Set("userIds", strconv.Itoa(userID))
	q.Set("dateFrom", dateFrom)
	q.Set("dateTo", dateTo)
	q.Set("stopAfter", "1000")
	q.Set("includeReferenced", "leaveTypes")

	var r leavetimeResponse
	if err := c.get(ctx, "/leavetime", q, &r); err != nil {
		return nil, err
	}

	types := make(map[int]string, len(r.LeaveTypes))
	for key, t := range r.LeaveTypes {
		id := t.ID
		if id == 0 {
			if parsed, err := strconv.Atoi(key); err == nil {
				id = parsed
			}
		}
		types[id] = t.Name
	}
	c.log.Debug("fetched leavetime", "user", userID, "from", dateFrom, "to", dateTo, "entries", len(r.Data))
	return &Leavetime{Entries: r.Data, Types: types}, nil
}

func (c *Client) FetchSchedule(ctx context.Context, userID int, dateFrom, dateTo string) ([]int, error) {
	q := url.Values{}
	q.Set("dateFrom", dateFrom)
	q.Set("dateTo", dateTo)

	var r scheduleResponse
	if err := c.get(ctx, "/users/"+strconv.Itoa(userID)+"/schedule", q, &r); err != nil {
		return nil, err
	}
	return r.Schedule, nil
}
