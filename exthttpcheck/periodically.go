/*
 * Copyright 2026 steadybit GmbH. All rights reserved.
 */

package exthttpcheck

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/steadybit/action-kit/go/action_kit_api/v2"
	"github.com/steadybit/action-kit/go/action_kit_sdk"
	"github.com/steadybit/extension-http/config"
	"github.com/steadybit/extension-kit/extbuild"
	"github.com/steadybit/extension-kit/extutil"
)

type httpCheckActionPeriodically struct{}

var (
	_ action_kit_sdk.Action[HTTPCheckState]           = (*httpCheckActionPeriodically)(nil)
	_ action_kit_sdk.ActionWithStatus[HTTPCheckState] = (*httpCheckActionPeriodically)(nil)
	_ action_kit_sdk.ActionWithStop[HTTPCheckState]   = (*httpCheckActionPeriodically)(nil)
)

func NewHTTPCheckActionPeriodically() action_kit_sdk.Action[HTTPCheckState] {
	return &httpCheckActionPeriodically{}
}

func (l *httpCheckActionPeriodically) NewEmptyState() HTTPCheckState {
	return HTTPCheckState{}
}

func (l *httpCheckActionPeriodically) Describe() action_kit_api.ActionDescription {
	widgetToUse := widgets
	if config.Config.EnableWidgetBackwardCompatibility {
		widgetToUse = widgetsBackwardCompatiblity
	}

	description := action_kit_api.ActionDescription{
		Id:              ActionIDPeriodically,
		Label:           "HTTP requests per second",
		Description:     "Sends HTTP requests at a fixed rate per second and checks the responses.",
		Version:         extbuild.GetSemverVersionStringOrUnknown(),
		Icon:            new(actionIconPeriodically),
		TargetSelection: targetSelection,
		Widgets:         widgetToUse,
		ParameterGroups: new([]action_kit_api.ParameterGroup{responseGroup}),
		Technology:      new("HTTP"),
		Kind:            action_kit_api.Check,
		TimeControl:     action_kit_api.TimeControlExternal,
		Parameters: []action_kit_api.ActionParameter{
			//------------------------
			// Request Definition
			//------------------------
			requestDefinition,
			method,
			urlParameter,
			headers,
			body,
			separator(5),
			//------------------------
			// Repetitions
			//------------------------
			repetitionControl,
			{
				Name:         "requestsPerSecond",
				Label:        "Requests per second",
				Description:  new("The number of requests per second. Should be between 1 and 10."),
				Type:         action_kit_api.ActionParameterTypeInteger,
				DefaultValue: new("1"),
				Required:     new(true),
				Order:        new(7),
				MinValue:     new(1),
			},
			duration,
			separator(9),
			//------------------------
			// Result Verification
			//------------------------
			resultVerification,
			successRate,
			statusCode,
			responsesContains,
			responseTimeMode,
			responseTime,
			responseTimeMeasurement,
			separator(17),

			//------------------------
			// Target Selection
			//------------------------
			targetSelectionParameter,

			//------------------------
			// Additional Settings
			//------------------------

			maxConcurrent,
			keepAlive,
			followRedirects,
			connectTimeout,
			readTimeout,
			insecureSkipVerify,
			withGroup(failEarly, groupResponse),
		},
		Status: new(action_kit_api.MutatingEndpointReferenceWithCallInterval{
			CallInterval: new("1s"),
		}),
		Stop: new(action_kit_api.MutatingEndpointReference{}),
	}

	if !config.Config.EnableLocationSelection {
		description.Parameters = filter(description.Parameters, func(p action_kit_api.ActionParameter) bool {
			return p.Type != action_kit_api.ActionParameterTypeTargetSelection
		})
		description.TargetSelection = nil
	}

	return description
}

func getDelayBetweenRequests(requestsPerSecond uint64) time.Duration {
	if requestsPerSecond > 0 {
		return time.Duration(uint64(time.Second) / requestsPerSecond)
	}
	return time.Second
}

func (l *httpCheckActionPeriodically) Prepare(ctx context.Context, state *HTTPCheckState, request action_kit_api.PrepareActionRequestBody) (*action_kit_api.PrepareResult, error) {
	requestsPerSecond := extutil.ToUInt64(request.Config["requestsPerSecond"])
	state.DelayBetweenRequests = getDelayBetweenRequests(requestsPerSecond)
	if state.DelayBetweenRequests < time.Millisecond {
		return &action_kit_api.PrepareResult{
			Error: &action_kit_api.ActionKitError{
				Title:  "The given number of requests is too high for the given duration",
				Detail: new("Please reduce the number of requests or increase the duration."),
			},
		}, nil
	}
	// Expected total requests over the step, used by the fail-early check. At least one request is
	// always sent, so clamp to 1 to avoid truncating sub-second durations to 0 (which would silently
	// disable fail-early).
	durationMs := extutil.ToInt64(request.Config["duration"])
	state.ExpectedRequests = max(requestsPerSecond*uint64(durationMs)/1000, 1)
	return prepare(ctx, request, state)
}

func (l *httpCheckActionPeriodically) Start(_ context.Context, state *HTTPCheckState) (*action_kit_api.StartResult, error) {
	return start(state)
}

func (l *httpCheckActionPeriodically) Status(_ context.Context, state *HTTPCheckState) (*action_kit_api.StatusResult, error) {
	return status(state)
}

func (l *httpCheckActionPeriodically) Stop(_ context.Context, state *HTTPCheckState) (*action_kit_api.StopResult, error) {
	return stop(state)
}

func (l *httpCheckActionPeriodically) getExecutionRunData(executionID uuid.UUID) (*httpChecker, error) {
	return loadHttpChecker(executionID)
}
