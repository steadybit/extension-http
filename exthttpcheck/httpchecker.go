// Copyright 2025 steadybit GmbH. All rights reserved.

package exthttpcheck

import (
	"context"
	"crypto/tls"
	"errors"
	"io"
	"net"
	"net/http"
	"net/http/httptrace"
	"slices"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"
	"github.com/steadybit/action-kit/go/action_kit_api/v2"
	"github.com/steadybit/extension-kit/extmask"
	"go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/propagation"
	"go.opentelemetry.io/otel/trace"
)

type counters struct {
	requested atomic.Uint64 // stores the number of requests for each execution
	started   atomic.Uint64 // stores the number of requests for each execution
	success   atomic.Uint64 // stores the number of successful requests for each execution
	failed    atomic.Uint64 // stores the number of failed requests for each execution
}

type httpChecker struct {
	wg          sync.WaitGroup
	work        chan struct{} // stores the work for each execution
	ctx         context.Context
	ctxCancel   context.CancelFunc
	metrics     chan action_kit_api.Metric
	counters    counters // stores the counters for each execution
	tickerDelay time.Duration
	maxRequests uint64
	logger      zerolog.Logger
	httpClient  http.Client
	// transport is the client's underlying transport. otelhttp's wrapping transport does not
	// forward CloseIdleConnections, so shutdown needs it directly to release kept-alive connections.
	transport *http.Transport
}

func newHttpChecker(parentCtx context.Context, state *HTTPCheckState) *httpChecker {
	// Preserve the agent's OTel span context as the parent for probe spans, but
	// decouple from parentCtx's lifetime (it is cancelled when Prepare returns).
	ctx, cancel := context.WithCancel(context.Background())
	ctx = trace.ContextWithSpanContext(ctx, trace.SpanContextFromContext(parentCtx))
	httpClient, transport := createHttpClient(state)
	checker := &httpChecker{
		work:        make(chan struct{}, state.MaxConcurrent),
		ctx:         ctx,
		ctxCancel:   cancel,
		metrics:     make(chan action_kit_api.Metric, 1000), // buffered channel to avoid blocking on metrics collection
		counters:    counters{},
		tickerDelay: state.DelayBetweenRequests,
		maxRequests: state.NumberOfRequests,
		logger:      log.With().Str("executionId", state.ExecutionID.String()).Logger(),
		httpClient:  httpClient,
		transport:   transport,
	}

	checker.startWorkers(state)

	return checker
}

func (c *httpChecker) startWorkers(state *HTTPCheckState) {
	for w := 1; w <= int(state.MaxConcurrent); w++ {
		c.wg.Go(func() {
			c.logger.Trace().Msgf("Started worker %d", w)
			defer func() { c.logger.Trace().Msgf("Worker %d done", w) }()
			for {
				select {
				case <-c.ctx.Done():
					return
				case _, ok := <-c.work:
					if !ok {
						return
					}
					if req, err := createRequest(c.ctx, state); err == nil {
						c.performRequest(req, state)
					} else {
						c.logger.Error().Err(err).Msg("Failed to create request")
					}
				}
			}
		})
	}
}

func (c *httpChecker) start() {
	c.logger.Trace().Msg("Starting httpChecker")
	ticker := time.NewTicker(c.tickerDelay)

	c.work <- struct{}{}
	c.counters.requested.Add(1)
	c.logger.Debug().Msgf("Scheduled first Request at %v", time.Now())

	go func() {
		defer func() {
			ticker.Stop()
			close(c.work)
		}()

		for {
			select {
			case t := <-ticker.C:
				select {
				case c.work <- struct{}{}:
					counter := c.counters.requested.Add(1)
					c.logger.Debug().Msgf("Scheduled Request at %v", t)
					if c.maxRequests > 0 && counter >= c.maxRequests {
						return
					}
				default:
					c.logger.Debug().Msgf("Dropping tick at %v, all workers busy", t)
				}

			case <-c.ctx.Done():
				return
			}
		}
	}()
}

func (c *httpChecker) performRequest(req *http.Request, state *HTTPCheckState) {
	tracer := newRequestTracer()
	// Bounds the whole probe (connect, headers and body read), the way
	// http.Client.Timeout used to, but as a plain deadline so a timed-out probe
	// always reports context.DeadlineExceeded.
	ctx, cancel := context.WithTimeout(req.Context(), state.ReadTimeout)
	defer cancel()
	req = req.WithContext(httptrace.WithClientTrace(ctx, &tracer.ClientTrace))

	if zerolog.GlobalLevel() == zerolog.TraceLevel {
		c.logger.Trace().Any("headers", extmask.MaskHeaders(req.Header)).Str("body", state.Body).Msgf("Requesting %s %s", req.Method, req.URL.Redacted())
	} else {
		c.logger.Debug().Msgf("Requesting %s %s", req.Method, req.URL.Redacted())
	}

	started := time.Now()
	c.counters.started.Add(1)

	response, err := c.httpClient.Do(req)
	if err != nil {
		if errors.Is(err, context.Canceled) {
			c.logger.Trace().Msg("Request was cancelled")
			return
		}
		c.logger.Warn().Err(err).Msg("Failed to execute request")
		now := time.Now()

		errorClasses := classifyError(err)
		responseStatusWasExpected := errorWasExpected(state.ExpectedStatusCodes, errorClasses)
		c.onError(req, err, errorClasses[0], float64(now.Sub(started).Milliseconds()), responseStatusWasExpected)
	} else {
		var bodyBytes []byte
		var bodyErr error
		if response.Body != nil {
			if bodyBytes, bodyErr = io.ReadAll(response.Body); bodyErr != nil {
				c.logger.Error().Err(bodyErr).Msg("Failed to read response body")
			}
		}
		// The full response has now been read — mark the last byte for the
		// time-to-last-byte measurement.
		tracer.markLastByteReceived()

		if zerolog.GlobalLevel() == zerolog.TraceLevel {
			c.logger.Trace().Str("status", response.Status).Bytes("body", bodyBytes).Any("headers", extmask.MaskHeaders(response.Header)).Msgf("Got response for %s %s", req.Method, req.URL.Redacted())
		} else {
			c.logger.Debug().Str("status", response.Status).Int("body-size", len(bodyBytes)).Msgf("Got response for %s %s", req.Method, req.URL.Redacted())
		}

		responseStatusWasExpected := slices.Contains(state.ExpectedStatusCodes, strconv.Itoa(response.StatusCode))
		responseBodyWasSuccessful := true
		if state.ResponsesContains != "" {
			if len(bodyBytes) == 0 || bodyErr != nil {
				responseBodyWasSuccessful = false
			} else {
				responseBodyWasSuccessful = strings.Contains(string(bodyBytes), state.ResponsesContains)
			}
		}

		responseTime := tracer.responseTime(state.ResponseTimeMeasurement)
		var responseTimeWasSuccessful bool
		switch state.ResponseTimeMode {
		case "SHORTER_THAN":
			responseTimeWasSuccessful = responseTime <= state.ResponseTime
		case "LONGER_THAN":
			responseTimeWasSuccessful = responseTime >= state.ResponseTime
		default:
			responseTimeWasSuccessful = true
		}

		c.onResponse(req, response, tracer, responseTime, responseStatusWasExpected, responseBodyWasSuccessful, responseTimeWasSuccessful)

		if response.Body != nil {
			_ = response.Body.Close()
		}
	}
}

// idleConnTimeout bounds how long a kept-alive connection stays open unused. Checkers close their
// idle connections on stop; this is the backstop for a checker that is never stopped.
const idleConnTimeout = 30 * time.Second

func createHttpClient(state *HTTPCheckState) (http.Client, *http.Transport) {
	// All workers share this transport and point to one target, so keep at most one idle
	// connection per worker: with keep-alive enabled every worker can reuse its connection,
	// and no more connections are held open than the check runs concurrently.
	maxIdle := int(max(state.MaxConcurrent, 1))
	transport := &http.Transport{
		MaxIdleConns:        maxIdle,
		MaxIdleConnsPerHost: maxIdle,
		DisableKeepAlives:   !state.KeepAlive,
		IdleConnTimeout:     idleConnTimeout,
		DialContext:         (&net.Dialer{Timeout: state.ConnectionTimeout}).DialContext,
		TLSClientConfig: &tls.Config{
			InsecureSkipVerify: state.InsecureSkipVerify,
		},
	}
	// otelhttp.NewTransport creates a client span per probe.
	//
	// Note on span volume: probe spans always have a valid parent (the action's
	// span context), so parentbased samplers give them the action's decision and
	// do not thin them out — a sampled action trace carries every one of its
	// probes. Bounding them needs a non-parent-based sampler, e.g.
	// OTEL_TRACES_SAMPLER=traceidratio; probes share the action's trace id, so the
	// decision stays consistent within a trace.
	//
	// The read timeout lives on the request context rather than on http.Client.
	// Client.Timeout only takes net/http's fast path for a *http.Transport; with
	// the transport wrapped, it falls back to the legacy Request.Cancel path,
	// which arms a cancel channel and a context deadline at once and then reports
	// whichever fires first — making the "error" label on the response_time
	// metric flip between "context deadline exceeded" and "request canceled".
	// WithTracerProvider is required, not cosmetic: without it otelhttp derives
	// the tracer from the parent span in the request context, and our parent is
	// a non-recording span (we carry the action's span context forward with
	// trace.ContextWithSpanContext). A non-recording span reports a *noop*
	// TracerProvider, so the transport would silently emit no client spans at
	// all. Taking the global provider explicitly keeps probe spans real.
	// No propagation on probes. The target of an HTTP check is arbitrary
	// user-supplied input and is frequently a third party, so injecting
	// traceparent/tracestate/baggage would send internal trace ids — and whatever
	// an operator put in baggage — to hosts outside the customer's control, and
	// let an instrumented target parent its own spans onto our trace. An empty
	// composite propagator injects nothing while otelhttp still records the
	// client span locally. It also leaves user-configured headers alone, which
	// the default propagator would overwrite via HeaderCarrier.Set.
	client := http.Client{Transport: otelhttp.NewTransport(transport,
		otelhttp.WithTracerProvider(otel.GetTracerProvider()),
		otelhttp.WithPropagators(propagation.NewCompositeTextMapPropagator()),
	)}

	if !state.FollowRedirects {
		client.CheckRedirect = func(req *http.Request, via []*http.Request) error {
			return http.ErrUseLastResponse
		}
	}
	return client, transport
}

func (c *httpChecker) onError(req *http.Request, err error, errorType string, responseTime float64, responseStatusWasExpected bool) {
	// An error that matched the expected status codes is reported under "expected_error" instead of "error",
	// so the widget's "Failure" group (keyed on "error" being set) does not match it and it shows as successful.
	errorKey := "error"
	if responseStatusWasExpected {
		errorKey = "expected_error"
	}
	c.metrics <- action_kit_api.Metric{
		Metric: map[string]string{
			"url":                  req.URL.Redacted(),
			errorKey:               err.Error(),
			"error_type":           errorType,
			"expected_http_status": strconv.FormatBool(responseStatusWasExpected),
		},
		Name:      new("response_time"),
		Value:     responseTime,
		Timestamp: time.Now(),
	}

	if responseStatusWasExpected {
		c.counters.success.Add(1)
	} else {
		c.counters.failed.Add(1)
	}
}

func (c *httpChecker) onResponse(req *http.Request, res *http.Response, tracer *requestTracer, responseTime time.Duration, responseStatusWasExpected bool, responseBodyWasSuccessful bool, responseTimeWasSuccessful bool) {
	c.metrics <- action_kit_api.Metric{
		Name: new("response_time"),
		Metric: map[string]string{
			"url":                                 req.URL.Redacted(),
			"http_status":                         strconv.Itoa(res.StatusCode),
			"expected_http_status":                strconv.FormatBool(responseStatusWasExpected),
			"response_constraints_fulfilled":      strconv.FormatBool(responseBodyWasSuccessful),
			"response_time_constraints_fulfilled": strconv.FormatBool(responseTimeWasSuccessful),
		},
		Value:     float64(responseTime.Milliseconds()),
		Timestamp: tracer.firstByteReceivedTime(),
	}

	if responseStatusWasExpected && responseBodyWasSuccessful && responseTimeWasSuccessful {
		c.counters.success.Add(1)
	} else {
		c.counters.failed.Add(1)
	}
}

func (c *httpChecker) shutdown() {
	c.logger.Trace().Msg("Shutting down httpChecker")
	c.ctxCancel()
	c.wg.Wait()
	// Release the kept-alive connection (and its read/write goroutines) instead of leaving it
	// open until the target closes it. No-op when keep-alive is disabled.
	if c.transport != nil {
		c.transport.CloseIdleConnections()
	}
	c.logger.Trace().Msg("Shutdown httpChecker")
}

func (c *httpChecker) getLatestMetrics() []action_kit_api.Metric {
	metrics := make([]action_kit_api.Metric, 0, len(c.metrics))
	for {
		select {
		case metric := <-c.metrics:
			c.logger.Trace().Msgf("Status Metric: %v", metric)
			metrics = append(metrics, metric)
		default:
			c.logger.Trace().Msg("No more metrics available")
			return metrics
		}
	}
}

func createRequest(ctx context.Context, state *HTTPCheckState) (*http.Request, error) {
	var body io.Reader
	if state.Body != "" {
		body = strings.NewReader(state.Body)
	}
	var method = "GET"
	if state.Method != "" {
		method = state.Method
	}

	request, err := http.NewRequestWithContext(ctx, strings.ToUpper(method), state.URL.String(), body)
	if err == nil {
		for k, v := range state.Headers {
			request.Header.Add(k, v)
		}
	}
	return request, err
}
