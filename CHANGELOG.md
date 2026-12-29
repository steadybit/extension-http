# Changelog

## Unreleased

- fix: release binaries are no longer built with coverage instrumentation; it was meant for e2e test builds only
- feat(chart): optional NetworkPolicy that only admits the Steadybit agent to the extension port (`networkPolicy.create` or `global.networkPolicy.create`, off by default)

## v1.1.4

### Dependency updates

- github.com/steadybit/action-kit/go/action_kit_test v1.4.17 → v1.4.18
- github.com/steadybit/discovery-kit/go/discovery_kit_api v1.8.0 → v1.9.0
- go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp v0.72.0 → v0.73.0
- go.opentelemetry.io/proto/otlp v1.11.1 → v1.12.0
- golang.org/x/net v0.63.0 → v0.64.0
- google.golang.org/genproto/* v0.0.0-20261202194610-22e8acf14972 → v0.0.0-20261208174415-ec42e8b014cb (2 modules)
- k8s.io/api v0.37.2 → v0.37.3
- k8s.io/apimachinery v0.37.2 → v0.37.3
- k8s.io/client-go v0.37.2 → v0.37.3
- k8s.io/streaming v0.37.2 → v0.37.3

## v1.1.3

- fix: hints and error details state the fact or the next step directly, without "please"
- fix: texts quote values and labels with double quotes instead of single quotes
- fix: sentence case for all user-visible labels, following the [wording guide](https://github.com/steadybit/extension-kit/blob/main/docs/wording.md)

### Dependency updates

- github.com/cenkalti/backoff/v7 v7.0.3 (added)
- github.com/ebitengine/purego v0.11.2 (added)
- github.com/elastic/go-sysinfo v1.15.5 → v1.16.0
- github.com/getkin/kin-openapi v0.153.0 → v0.154.0
- github.com/grpc-ecosystem/grpc-gateway/v2 v2.31.0 → v2.34.0
- github.com/steadybit/action-kit/go/action_kit_sdk v1.4.3 → v1.4.4
- github.com/steadybit/discovery-kit/go/discovery_kit_sdk v1.6.0 → v1.6.1
- github.com/steadybit/extension-kit v1.13.2 → v1.13.4
- go.opentelemetry.io/otel/* v1.47.0 → v1.48.0 (2 modules)
- golang.org/x/exp v0.0.0-20260908205506-85c1c2202aba → v0.0.0-20261113113407-e3970619a1a4
- golang.org/x/net v0.62.0 → v0.63.0
- golang.org/x/term v0.47.0 → v0.48.0
- google.golang.org/genproto/* v0.0.0-20260928230214-8a89bd6388cc → v0.0.0-20261202194610-22e8acf14972 (2 modules)
- google.golang.org/grpc v1.84.0 → v1.85.0

## v1.1.2

- build(deps): bump alpine from 3.24 to 3.25
- build(deps): bump go.opentelemetry.io/otel from 1.47.0 to 1.48.0
- build(deps): bump go.opentelemetry.io/otel/sdk from 1.47.0 to 1.48.0
- build(deps): bump go.opentelemetry.io/otel/trace from 1.47.0 to 1.48.0
- chore(deps): bump extension-kit to v1.13.1 and discovery-kit SDK to v1.5.1
- chore(deps): update action_kit_sdk to v1.4.3 and discovery_kit_sdk to v1.5.2
- chore(deps): update discovery_kit_sdk to v1.5.3
- chore(deps): update discovery_kit_sdk to v1.6.0
- chore: redact credential headers in the traced http check request and response
- chore: redact passwords in logged and reported check URLs
- chore: stop passing the unused token to ghcr-cleanup (#224)
- feat: the HTTP checks have clearer names and descriptions: "HTTP (Requests / s)" is now "HTTP requests per second" and "HTTP (# of Requests)" is now "HTTP total requests". Existing experiments keep working, the action IDs are unchanged
- fix: targets no longer disappear while the extension runs its first discovery after a restart. Until that discovery has finished, the extension tells the agent that it is not ready yet instead of reporting no targets, and the agent keeps the targets it already had. Needs [agent 2.5.1](https://changelog.steadybit.com/#agent-2.5.1) or later.

## v1.1.1

- build(deps): bump github.com/KimMachineGun/automemlimit
- build(deps): bump github.com/steadybit/extension-kit
- build(deps): bump the steadybit group with 2 updates
- chore: remove invalid artifacthub.io/images annotation
- ci: CLA check with a GitHub App token (#216)
- ci: restart test environments without the deployer token (#221)
- ci: stop passing unused secrets to the shared workflow (#220)

## v1.1.0

- build(deps): bump github.com/steadybit/discovery-kit/go/discovery_kit_sdk
- chore: mark 'Keep-Alive' parameter as optional again (#215)
- chore: mark 'Keep-Alive' parameter as required (#214)
- feat: Keep-Alive parameter for HTTP checks (#209)
- fix: shorten Keep-Alive parameter tooltip (#213)

## v1.0.61

- build(deps): bump github.com/steadybit/action-kit/go/action_kit_api/v2
- chore(deps): bump golang.org/x/net to v0.62.0
- feat(check): allow expecting requests without HTTP status (refused, timeout, reset, dns, tls, unreachable) (#206)
- feat: HTTP checks show their parameters in the groups "Request Content", "Expected Response" and "HTTP Client Behavior" on platforms that support parameter groups, with a few parameters slightly reordered
- feat: HTTP checks have a "Keep-Alive" parameter (HTTP Client Behavior, disabled by default) to reuse connections between requests
- feat: show HTTP check parameters in named groups (#207)
- refactor(check): share widget group and tooltip definitions (#208)

## v1.0.60

- build(deps): bump github.com/KimMachineGun/automemlimit
- build(deps): bump github.com/steadybit/action-kit/go/action_kit_test
- build(deps): bump github.com/steadybit/extension-kit
- build(docker): build with golang:1.27-alpine to pick up Go patch releases

## v1.0.59

- build(deps): bump go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp
- build(deps): bump goreleaser/goreleaser from v2.18.2 to v2.18.3
- chore(deps): bump golang.org/x/net to v0.61.0
- chore(deps): update go toolchain to 1.27.2

## v1.0.58

- build(deps): bump go.opentelemetry.io/proto/otlp from 1.11.0 to 1.11.1

## v1.0.57

- build(deps): bump github.com/steadybit/action-kit/go/action_kit_test

## v1.0.56

- Add OpenTelemetry tracing support
- Require extensionlib 1.6.0 so the otel values take effect
- Depend on extension-kit v1.12.1
- Update dependencies

## v1.0.55

- build(deps): bump goreleaser/goreleaser from v2.17.1 to v2.18.1
- chore(deps): bump github.com/KimMachineGun/automemlimit from 0.7.5 to 1.0.0
- feat: Response Time Measurement (time to first byte / last byte) for HTTP checks (#187)

## v1.0.54

- build(deps): bump github.com/steadybit/action-kit/go/action_kit_test

## v1.0.53

- build(deps): bump github.com/steadybit/action-kit/go/action_kit_test
- build(deps): bump github.com/stretchr/testify from 1.11.1 to 1.12.1

## v1.0.52

- chore(deps): bump steadybit kits and drop Go patch pin (#184)
- chore(deps): pin goreleaser build toolchain to go1.26.6
- chore(deps): use go-version-file, drop patch pin (go 1.26) (#183)

## v1.0.51

- fix: differentiate transport errors and HTTP status codes in the bandwidth check's metric instead of collapsing them into a bare failure count, and report the status code for every response received
- fix: report bandwidth check failures the same way the other HTTP checks do (#180)
- refactor: reduce cognitive complexity of bandwidthChecker.emitWindowMetric (#181)
- refactor: reduce cognitive complexity of bandwidthChecker.emitWindowMetric (#182)

## v1.0.50

- chore: consistent title casing for parameter labels
- feat: support filtering targets out of discovery
- fix: prevent response time verification value from silently resetting (#179)
- fix: response time verification value could not be unset and silently reverted to its default; the verification mode and response time are now required fields with clarified labels and tooltips

## v1.0.49

- chore(deps): update dependencies

## v1.0.48

- build(deps): bump goreleaser/goreleaser from v2.17.0 to v2.17.1

## v1.0.47

- fix: prevent HTTP check stop from deadlocking when prepared but never started
- fix: stop the HTTP check no longer deadlocks when an action is prepared but stopped without being started; workers now honor context cancellation

## v1.0.46

- Add a "Fail early" option to the HTTP checks (Requests/s, Fixed number of Requests, and Bandwidth). When enabled, the check fails as soon as enough requests (or measurement windows) have failed that the required success rate can no longer be reached, instead of waiting for the end of the step. Disabled by default, matching the previous behavior of evaluating the success rate only at the end.
- build(deps): bump github.com/steadybit/extension-kit
- chore(deps): bump go to 1.26.5 (#175)
- ci: skip build on .trivyignore.yml-only changes [skip ci]
- feat(http checks): add fail early option (#170)
- refactor: register extension index via exthttp.RegisterRevisionedHandler (#176)

## v1.0.45

- build(deps): bump github.com/steadybit/action-kit/go/action_kit_sdk
- build(deps): bump github.com/steadybit/discovery-kit/go/discovery_kit_sdk
- build(deps): bump goreleaser/goreleaser from v2.16.0 to v2.17.0
- chore: add Claude Code workflows (#168)
- chore: silence SonarQube finding on secrets: inherit in Claude workflows
- fix: bandwidth check no longer fails when measured throughput is healthy
- fix: cancel bandwidth requests on stop and reject maxConcurrent of 0
- fix: cancel in-flight bandwidth-check requests on stop so workers blocked on a slow or stalled endpoint no longer leak their goroutine and connection
- fix: reject a `maxConcurrent` of 0 in the HTTP check actions instead of deadlocking the request scheduler

## v1.0.44

- build(deps): bump github.com/steadybit/extension-kit
- chore(deps): bump golang.org/x/net to v0.55.0 (CVE-2026-39821) (#162)

## v1.0.43

- build(deps): bump alpine from 3.23 to 3.24

## v1.0.42

- build(deps): bump goreleaser/goreleaser from v2.15.4 to v2.16.0
- chore: update to go 1.26.4
- feat: add weekly auto patch-release workflow
- fix(e2e): add untrusted local server for bad-ssl tests
- fix(e2e): use local self-signed server for insecureSkipVerify test

## v1.0.41

- Support discovery group attribute via `STEADYBIT_EXTENSION_DISCOVERY_GROUP` env var (or `discovery.group` Helm value) — when set, the extension adds `steadybit.group=<value>` to every discovered target
- Update dependencies

## v1.0.40

- Bump Go to 1.26.3
- Update dependencies

## v1.0.39

- Bump Go to 1.26.2
- Update dependencies

## v1.0.38

- Bump Go to 1.25.9
- Update dependencies

## v1.0.37

- Support if-none-match for the extension list endpoint
- Update dependencies

## v1.0.36

- feat: add http bandwidth check
- feat: add request-aware timeout header
- feat(chart): split image.name into image.registry + image.name
- fix: allow less than one http requests per second
- fix: deadlock on stop when metric channel is fully packed
- fix: cancel in-flight requests when stopping periodic http checks
- fix: cancel fixed amount checks when at deadline
- fix: handle zero completed requests in success rate check
- fix: prevent worker from dying permanently on request creation failure
- fix: prevent ticker goroutine from blocking on stop signal
- Support global.priorityClassName
- Update alpine packages in Docker image to address CVEs
- Update dependencies

## v1.0.35

- Wait for inflight requests when stopping
- Update dependencies

## v1.0.34

- Update dependencies

## v1.0.33

- Update dependencies

## v1.0.32

- Update dependencies

## v1.0.31
- `Responses contain` verification input was changed to a textarea to allow multi-line inputs.

## v1.0.30

- Fix: `Responses contain` verification parameters were renamed with v1.0.29. Existing experiment design will not verify the response if a paramter was set. This fix will revert the change and use the old parameter name.
  - If you have designed experiments with HTTP check `v1.0.29` and used the `Responses contain` verification parameter, you need to migrate experiment designs after updating to `v1.0.30`.
  - **Migration for SaaS Customers** Please reach out to us.
  - **Migration for On-Prem Customers**
    - How to check whether you're affected? If the query below returns any rows, you need to migrate after updating to `v1.0.30` and having a database backup in place
        ```sql
        SELECT es.experiment_key, es.custom_label, esa.action_id, es.parameters
          FROM sb_onprem.experiment_step es JOIN sb_onprem.experiment_step_attack esa ON es.id = esa.id
          WHERE esa.action_id IN ('com.steadybit.extension_http.check.periodically', 'com.steadybit.extension_http.check.fixed_amount')
          AND parameters ? 'responsesContain';
        ```
    - How to migrate existing experiments? After you've done a database backup, execute the following SQL
        ```sql
         UPDATE sb_onprem.experiment_step SET parameters = jsonb_set(parameters - 'responsesContain','{responsesContains}', parameters -> 'responsesContain')
           WHERE id IN (
             SELECT es.id
               FROM sb_onprem.experiment_step es JOIN sb_onprem.experiment_step_attack esa ON es.id = esa.id
               WHERE esa.action_id IN ('com.steadybit.extension_http.check.periodically', 'com.steadybit.extension_http.check.fixed_amount')
               AND parameters ? 'responsesContain'
           );
        ```

## v1.0.29

- updated depencies

## v1.0.28

- chore: trace logging for requests/responses

## v1.0.27

- ability to import own certificates for TLS connections
- ability to ignore TLS errors for http connections
- Updated dependencies

## v1.0.26

- Fix success rate not correctly calculated when there are unfinished requests

## v1.0.25

- Add hint describing the behavior of the fixed amount check and lower the default duration to 2 seconds
- Fix memory lead in the http check

## v1.0.24

- Update dependencies
- Failing HTTP requests are shown yellow instead of red

## v1.0.23

- Location selection for http checks (can be enabled via STEADYBIT_EXTENSION_ENABLE_LOCATION_SELECTION env var, requires platform => 2.1.27)
- Use "error" in the expected HTTP status code field to verify that requests are returning an error
- Use uid instead of name for user statement in Dockerfile

## v1.0.22

- Update dependencies (go 1.23)

## v1.0.21

- Added an option to verify response times

## v1.0.20

- Update dependencies

## v1.0.19

- Update dependencies (go 1.22)
- Improved status code constraint parsing

## v1.0.18

- Update dependencies

## v1.0.17

- Update dependencies

## v1.0.16

- Update dependencies

## v1.0.15

- Update dependencies

## v1.0.14

- Update dependencies
- Fix response time calculation

## v1.0.13

- Fix "Response Contains" check

## v1.0.12

- Possibility to exclude attributes from discovery

## v1.0.11

- update dependencies

## v1.0.10

- migration to new unified steadybit actionIds and targetTypes

## v1.0.9

- update dependencies

## v1.0.8

 - fix invalid url causing panics
 - fixes for the linux packaging

## v1.0.7

 - add support for unix domain sockets

## v1.0.6

 - use read only file system

## v1.0.5

 - fix: success rate calculation

## v1.0.3

 - Renaming the actions

## v1.0.2

 - Some cleanup

## v1.0.1

 - Initial release
