package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"
)

type mode int

const authEnv = "WHOXY_APIKEY"

const (
	UNSET mode = iota
	COMPANY
	EMAIL
	NAME    // Rarely used in BB
	KEYWORD // Rarely used in BB, 50_000 results per call
)

type Whoxy struct {
	client   *http.Client
	ApiKey   string // If not provided, authEnv used (compatibility with CLI and LIB usage)
	Query    string
	Selector mode
	page     int
}

var ErrStatusCode = errors.New("wrong status code")
var ErrApiCode = errors.New("wrong api code") // Sends if specific error undetected
var ErrBalance = errors.New("balance error")
var errPageNumber = errors.New("page number out of range")
var errEmptyResults = errors.New("empty results")

func NewWhoxy(apiKey, query string, selector mode) *Whoxy {
	return &Whoxy{
		client:   reliableClient,
		ApiKey:   apiKey,
		Query:    query,
		Selector: selector,
		page:     1,
	}
}

func (w *Whoxy) GetDomains(ctx context.Context) (map[string]struct{}, error) {
	domains := make(map[string]struct{})
	for {
		d, err := w.getNextPage(ctx)
		if errors.Is(err, errPageNumber) {
			break
		}
		if err != nil {
			return domains, err
		}
		for _, domain := range d {
			domains[domain] = struct{}{}
		}
	}
	return domains, nil
}

func (w *Whoxy) getNextPage(ctx context.Context) ([]string, error) {
	var resp *http.Response
	var err error

	doRequest := func() error {
		r := must(http.NewRequestWithContext(ctx, http.MethodGet, w.buildURL(), nil))
		resp, err = w.client.Do(r)
		return err
	}

	try := retry("request", 3, time.Second)
	err = try(ctx, doRequest)
	if err != nil {
		return nil, err
	}
	defer func() {
		io.Copy(io.Discard, resp.Body)
		resp.Body.Close()
	}()

	if resp.StatusCode != http.StatusOK {
		return nil, ErrStatusCode
	}

	domains := make([]string, 0)
	if w.Selector == KEYWORD {
		var rd ResponseDomains
		err = json.NewDecoder(resp.Body).Decode(&rd)
		if err != nil {
			return nil, err
		}
		if err = checkErr(rd.Status, rd.StatusReason); err != nil {
			return nil, err
		}
		domains = parseDomains(rd.DomainNames)
		if len(domains) == 0 {
			return nil, errEmptyResults
		}
	} else {
		var rm ResponseMicro
		err = json.NewDecoder(resp.Body).Decode(&rm)
		if err != nil {
			return nil, err
		}
		if err = checkErr(rm.Status, rm.StatusReason); err != nil {
			return nil, err
		}
		if len(rm.SearchResult) == 0 {
			return nil, errEmptyResults
		}
		for _, r := range rm.SearchResult {
			domains = append(domains, r.DomainName)
		}
	}
	w.page++
	return domains, nil
}

// Api Reference https://www.whoxy.com/reverse-whois/
func (w *Whoxy) buildURL() string {
	u := must(url.Parse("https://api.whoxy.com"))
	uq := u.Query()
	uq.Set("reverse", "whois")
	uq.Set("mode", "micro")
	uq.Set("page", strconv.Itoa(w.page))
	uq.Set("key", w.getAuth())

	switch w.Selector {
	case COMPANY:
		uq.Set("company", w.Query)
	case EMAIL:
		uq.Set("email", w.Query)
	case NAME:
		uq.Set("name", w.Query)
	case KEYWORD:
		uq.Set("mode", "domains")
		uq.Set("keyword", w.Query)
	default:
		panic("not implemented")
	}

	u.RawQuery = uq.Encode()
	return u.String()
}

func (w *Whoxy) getAuth() string {
	if w.ApiKey != "" {
		return w.ApiKey
	}
	apiKey := os.Getenv(authEnv)
	if apiKey == "" {
		slog.Error(fmt.Sprintf("Auth not provided, set \"%s\" in env", authEnv))
		os.Exit(2)
	}
	return apiKey
}

func parseDomains(domains string) []string {
	if len(domains) == 0 {
		return make([]string, 0)
	}
	return strings.Split(domains, ", ")
}

func checkErr(status int, statusReason string) error {
	if status != 0 {
		return nil
	}
	switch statusReason {
	case "Zero Account Balance":
		slog.Error("Whoxy api key balance error")
		return ErrBalance
	case "Invalid Page Number":
		return errPageNumber
	default:
		return ErrApiCode
	}
}

func must[T any](val T, err error) T {
	if err != nil {
		slog.Error("Fatal", slog.Any("err", err))
		os.Exit(1)
	}
	return val
}

func retry(action string, retries int, retryInterval time.Duration) func(context.Context, func() error) error {
	return func(ctx context.Context, f func() error) error {
		var err error
		for i := 1; retries <= 0 || i <= retries; i++ {
			select {
			case <-ctx.Done():
				return ctx.Err()
			default:
			}

			if i > 1 {
				slog.Warn("Retrying action",
					slog.String("action", action),
					slog.Int("attempt", i),
					slog.Duration("delay", retryInterval))
				time.Sleep(retryInterval)
			}

			if err = f(); err == nil {
				return nil
			}

			slog.Warn("Action failed",
				slog.String("action", action),
				slog.Int("attempt", i),
				slog.Any("error", err))
		}

		slog.Error("All retry attempts failed",
			slog.String("action", action),
			slog.Int("max_retries", retries),
			slog.Any("last_error", err))
		return err
	}
}
