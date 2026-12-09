---
title: Bound Endpoints reconciliation to affected backend targets
status: completed
review_status: approved
template_version: 3.1.0
skill_version: 2.1.1
created_at: 2026-12-05T16:13:04Z
---

# Bound Endpoints reconciliation to affected backend targets

Parent Strategy: [Remediate the three remaining Daybreak findings](../../strategies/completed/2026-12-06-remaining-daybreak-fixes.md), workstream W1. Its review is GO, its handoff is ready, and the user approved its boundaries with "この分割と範囲を承認します。" This child was requested with "それでは、計画をまとめて作成してください。"

## Objective and Requirement Authority

Observable objective: a relevant Endpoints change updates only its affected OCI backend targets, and an adapter does not submit an update when the requested effective backend membership already matches OCI. Legitimate reconciliation and the existing BackendSet settings remain intact.

Classification: ExecPlan. The event handler, persisted selection, reconciler, adapters, generated schema, and their tests form one complete runtime outcome within the approved W1 boundary. No additional Strategy is needed.

| ID | Authority | Requirement | Approval or source |
| --- | --- | --- | --- |
| W1-U1 | U | Correct Endpoints-triggered cross-service OCI update fanout and needless updates for unchanged effective membership. | Parent U1, approved Strategy W1; finding `acf_0f288e63397eb22835841aed7606a185`. |
| W1-R1 | R | Preserve supported registrar/service configuration, valid membership/port/weight changes, initial and Node-triggered full reconciliation, and the existing ownership of retries and errors. | Parent R1; `api/v1alpha1/lbregistrar_types.go`; current handlers/reconciler/provider. |
| W1-R2 | R | Preserve fetched BackendSet settings and the existing Classic LB SSL, persistence, and connection-limit correction. | Parent R1; both OCI adapters; `TestRegisterBackendsPreservesSettings`. |
| W1-R3 | R | Keep API copies, generated CRD schema, and the CRD portions of the installer consistent with any persisted selection field, while preserving the installer image and other resources for W3. | Parent W1 ownership and shared-manifest coordination; existing generation/installation consumers. |

## Scope and Existing Mechanism

Baseline: `2b66fa9b18ea63e0fe6c623dbe749108ea6fab26` in `/workspaces/oci-lb-controller`, plus the current uncommitted W1/W3 implementation. The repair starts from the reviewed working versions. Saved fix `arp_2d89043c235f424e95956965365d8e51`, revision 1, remains historical candidate evidence, not an accepted patch to reapply.

Owned deliverables:

- `internal/controller/endpoints_handler.go`, `node_handler.go`, and `lbregistrar_controller.go`: event filtering, target selection, and its lifecycle.
- `internal/controller/cloud/oci/loadbalancer/loadbalancer.go` and `internal/controller/cloud/oci/networkloadbalancer/networkloadbalancer.go`: suppress unchanged membership updates at the existing update boundary.
- `internal/controller/endpoints_handler_test.go`, `endpoints_handler_multisvc_test.go`, `node_handler_test.go`, `lbregistrar_controller_unit_test.go`, `lbregistrar_controller_reconcile_test.go`, and the two existing adapter test files: executed regression evidence.
- `api/v1alpha1/lbregistrar_types.go`, `lbregistrar_types_test.go`, `zz_generated.deepcopy.go`, `config/crd/bases/nodes.peppy-ratio.dev_lbregistrars.yaml`, and CRD schema portions of `dist/install.yaml`: maintain the optional pending selection and the last successfully applied spec generation.

Read-only dependencies include `internal/controller/cloud/oci/provider.go`, `models/models.go`, `suite_test.go`, `Makefile`, and the installer kustomizations. No Go dependency upgrade, EndpointSlice migration, new scheduler/rate limiter, per-backend flag policy, release/image change, or Dev Container/E2E fix is included.

The current working implementation persists `status.pendingServices`, expands selected backend groups, and compares backend IP/port/weight multisets. Review reproduced three remaining defects: F1 drops same-ready-IP Endpoints port changes that accompany a changed Service NodePort; F2 consumes a selection after the registrar spec has changed and can reach Ready without applying that change; F3 treats matching empty IP strings as an unchanged Classic backend identity. These are actionable corrections under W1-U1/R1. Keep the existing scoped Endpoints deprecation annotations and the Classic settings preservation protected by W1-R2.

### Selection and State Contract

Use the candidate's additive optional pending-service representation as the starting design. It is necessary because the current phase alone cannot distinguish targeted work from a full refresh. Its owner is W1; the observable proof is isolated backend calls plus preserved pending/full-refresh behavior. No independent queue service or persisted external index is needed.

Selection must follow the same effective Service/Services precedence as registration. A selected service identifies an affected backend group, resolved from the registrar's LoadBalancerId and each entry's explicit or inherited BackendSetName. Expand that group to all configured entries that address it and preserve their existing order. This retains the current final outcome when multiple valid ServiceSpecs share one BackendSet, while leaving distinct backend groups untouched. Do not reject previously accepted shared-target configurations, silently union their backends, or adopt the candidate's service-only filtering unchanged. This is a compatibility correction inside W1-R1, not a new shared-target policy.

An absent/empty selection in a pending phase means full refresh. Ready has no pending selection and retains the last successfully applied spec generation. Use one additive optional `status.observedGeneration` marker, represented by a nullable integer so missing state is distinguishable from an explicit value. Record the current `metadata.generation` only when registration succeeds and the Ready status write succeeds. Narrow an Endpoints refresh, or merge an existing targeted selection, only when that marker matches the current spec generation. Missing or mismatched generation in Ready, targeted Pending, or targeted Registering requires a full refresh using the latest spec. Persist promotion of an existing targeted request before OCI processing. Retain the last observed generation on promotion and failure; never advance it when selecting work, merging events, or failing registration.

This single marker covers both orderings of F2: a spec change after targeted work was selected, and a spec change while Ready followed by a qualifying Endpoints event. A marker that exists only while pending cannot distinguish the second ordering. An object written before this field conservatively performs a full refresh on its next qualifying event, then supports targeted refreshes after successful generation recording. Do not add a second pending-generation marker.

The existing resource-version conflict check still protects in-flight consumption; it does not replace the generation marker because a spec change can precede the next reconciliation read. The CRD status subresource already supplies the required generation semantics: spec changes advance generation, while metadata/status changes do not, as documented by [Kubernetes](https://kubernetes.io/docs/tasks/extend-kubernetes/custom-resources/custom-resource-definitions/#status-subresource). Verify that behavior with the existing local envtest consumer. Fake-client tests must model generation increments explicitly rather than assume API-server defaulting.

### Cross-Cutting Invariant and Update/Phase Matrix

Triage: `required` for F1/F2, owned completely by W1. The invariant is that narrowing an existing reconciliation must not drop a legitimate port/configuration change, and Ready must not acknowledge unconsumed work. Producers are Endpoints events, Service port values, and registrar spec updates; classification occurs in the Endpoints handler and pending-status merge; selection resolves through the reconciler into effective backend groups; the public consumers are OCI requests and registrar status. F3 is a separate adapter identity-validity correction. The matrix below completes the required bounded analysis before corrective editing; no new workstream or scheduler is introduced.

| ID | Input and existing Phase/state | Required processing and public outcome | Observable proof |
| --- | --- | --- | --- |
| M1 | New plus initial, Endpoints, or Node work | Preserve initial full reconciliation from the latest spec; clear any pending selection and record the generation only after success. | Initial transition and full-registration tests. |
| M2 | Any phase; Endpoints metadata only, or equivalent ready-IP and port sets in a different order | Do not add work. Existing pending/full work and errors remain owned by the existing reconciliation. | Metadata, duplicate/reordered IP and port fixtures; no new status write. |
| M3 | Ready; changed ready IPs or changed Endpoints port identity, including unchanged IPs with a new Service NodePort | If the observed generation matches, select only the affected service/backend group. If it differs or is absent, select full refresh to include unapplied spec changes. Resolve the latest Service NodePort when registering. | Handler-to-Reconcile named-port test with TargetPort 80→443 and NodePort 30080→30443; shared/distinct groups; Ready → B weight update → A Endpoints and legacy Ready without a marker. |
| M4 | Targeted Pending; same observed generation; another relevant Endpoints event | Merge/deduplicate keys and preserve the observed generation. | Repeated/sibling keys and conflict-retry tests. |
| M5 | Full Pending or full Registering; relevant Endpoints event | Keep full refresh. Registering returns to Pending so an old completion cannot erase new work. | Full-refresh dominance and overlapping-event tests. |
| M6 | Targeted Pending or Registering; observed generation differs or is absent | Invalidate the narrow selection and promote/persist full refresh without advancing the observed generation. Apply the latest complete spec before Ready; subsequent events must not narrow it. | Both phases: B weight change after selecting A; A filtering disabled; missing-marker compatibility; failed promotion prevents OCI work; full-refresh retry after failure. |
| M7 | Registering; matching generation; relevant Endpoints event, or spec change during registration | Preserve new/merged work. A stale status write must conflict; the next pass merges current work or promotes stale selection to full refresh. | Inject Endpoints and spec updates during registration; assert calls, state, and successful eventual consumption. |
| M8 | Ready/Pending/Registering; Node create/delete | Request full refresh and clear the targeted selection; preserve the last observed generation and full dominance. | Existing Node tests plus promotion from a marked targeted selection. |
| M9 | Configuration error, registration failure, or failed status persistence | Preserve selected keys or the promoted full request, without advancing the observed generation. Keep existing configuration-error ownership and registration retry of 90 seconds; never claim successful consumption after a failed status write. | Captured errors/requeue duration/status after failure and retry. |
| M10 | Successful registration with no newer update | Transition to Ready, clear the pending selection, and record the applied generation only on successful status persistence. | Targeted/full success, DeepCopy/JSON checks, and conflict injection. |

For M2/M3, compare ready-IP sets and semantic Endpoints port identities without depending on order. Preserve meaningful name/port/protocol changes; do not treat port changes as metadata. This restores the existing Endpoints-triggered port refresh and does not add a new Service watcher. The matrix covers spec changes before and during pending work, including changes while Ready followed by a qualifying event. Standalone Ready-phase registrar/spec or Service changes without the existing qualifying event remain outside this correction. Node update and Generic event behavior remain unchanged.

Use status updates that detect conflicting resource versions, re-read and merge rather than overwriting concurrent work, and distinguish failed persistence from successful consumption. Keep registration retry ownership in the existing Reconcile path. Test the changed selection lifecycle with deterministic fake-client/interceptor cases; do not claim to repair every pre-existing event-delivery or status-write failure. If satisfying this bounded contract requires a different queue architecture or a change outside the owned paths, stop and return the concrete boundary issue.

For adapter no-op detection, compare the desired and fetched backend IP/port/weight multisets without depending on order. Missing fields and an empty fetched IP are incomplete identity and must not take the no-op path, even if the desired IP is also empty. Put this check at the comparison boundary in both adapters; unrelated GetBackendSet result filtering is not a substitute. Both empty sets may skip the update; clearing a nonempty set must still submit an empty desired list. Continue preserving existing BackendSet-level settings on requests that do change membership. No-op NLB calls must return without issuing an update or polling a nonexistent new WorkRequest.

## Change Procedure

All source commands run from the authorized checkout of `/workspaces/oci-lb-controller`, using the workspace environment. The main agent retains this plan and acceptance; after explicit implementation approval, assign one `implementer` the owned implementation/test paths under the supplied AGENTS.md delegation rules.

1. Before implementation, confirm the parent contract and current child review/approval, check `git status --short`, and re-read the owned files. Obtain the saved candidate only by its recorded ID/revision; do not apply the old combined temporary tree, which also contains the excluded fixes.
2. Add behavioral tests through the existing fake clients and `registerBackendsFunc`/adapter-client stubs. First establish failures on the baseline for metadata churn, unrelated target updates, and unchanged adapter membership. Separately exercise two ServiceSpecs sharing a BackendSet so the final ordered result is not changed by partial selection. Use valid fixtures; setup errors are not proof of the reported defect.
3. Implement the ready-IP plus semantic-port event comparison and the generation-bound selection described by M1-M10. First add regressions for F1/F2/F3 that fail behaviorally on the current implementation. Keep effective-group expansion, order, and precedence. Promote unknown/stale targeted selections before they can skip required configuration work, including after conflicts and errors.
4. Add the local membership-equality checks to both adapters before their update calls. Preserve request construction and existing settings on changed requests. Correct the candidate's scoped deprecation diagnostics.
5. Generate the API/schema artifacts through `make manifests generate`, then run `make fmt`. Inspect output against owned paths. In a disposable copy, use the existing installer producer with the explicit current image reference and carry back only W1's CRD schema changes. Do not change the manager image source or overwrite W3's image pin if W3 work has begun. Keep the original public image reference when W3 has not yet run.
6. Run the focused commands below, followed by `make test`, `make lint`, `go test ./... -coverprofile=coverage.out`, and `go tool cover -func coverage.out`. The full coverage total must remain at least 80%. Inspect generated changes and report environment/cache failures separately; do not silently change environment variables or executable selection to hide them.
7. The main agent reviews actual changes against W1-U1/R1-R3 across the complete handler-to-cloud path. Evaluate existing/new findings with `review-findings`, and return accepted in-scope corrections to the same implementer. Only after that review and the required executed proof may W1's current CRD output be handed to W3 for final installer generation.

Focused commands:

```sh
go test ./internal/controller -run 'TestEndpointsHandler|TestRefreshToPending|TestRegisterMultipleServices|TestLBRegistrarReconciler' -count=1
go test ./api/v1alpha1 ./internal/controller/cloud/oci/... -count=1
go test ./internal/controller/cloud/oci/loadbalancer -run '^TestRegisterBackendsPreservesSettings$' -count=1
```

For step 5, preserve the accepted W3 pin and run `make build-installer IMG=docker.io/norseto/oci-lb-registrar@sha256:32439187a1e481c365287f6fc88988793ff0ada55ac8ee1f8a45a6fe7783f093` only in a disposable integrated copy. Compare the 13 parsed documents against the pre-repair installer, allowing only W1's additive status schema in both CRDs; the controller image and other resources must remain identical. Repeat digest generation to prove stable output and recheck `IMG=controller:validation` in its separate copy against the repaired schema. The producer modifies manager kustomization in place, so carry back only authorized CRD hunks. No manager-source or README edit is needed for this repair.

Before any subsequently requested commit, repository AGENTS.md additionally requires successful `make vet`, `make test`, `make lint`, `make vulcheck`, and `make seccheck`. No commit or PR is requested here.

## Acceptance and Evidence

### Planned Evidence

| Requirement | Executed proof and expected observation |
| --- | --- |
| W1-U1 / W1-R1: event filtering | Exercise M2/M3, including equivalent/reordered port sets and the same-IP Service NodePort/TargetPort change. Metadata/equivalent events add no work; a meaningful port change refreshes the affected group. |
| W1-U1 / W1-R1: isolation and target meaning | Drive handler selection into registration with distinct backend groups and with a shared BackendSet. Capture registration targets and final desired lists: unrelated groups receive no calls; the affected shared group's existing ordered result is retained. |
| W1-R1: pending lifecycle | Execute M1 and M4-M10, including spec-generation changes before and during both pending/registration processing, unknown legacy selection markers, and failure after promotion. Capture final group membership/port/weight and phase; stale or failed work must not be falsely consumed. |
| W1-U1: cloud no-op | Execute both adapters with reordered equal IP/port/weight multisets and empty/equal sets. Observe zero updates and, for NLB, zero polling. Changed IP/port/weight/multiplicity/removal and incomplete identity, including the empty-IP F3 case, must not be suppressed as equal membership. |
| W1-R2 | Execute the existing seven Classic preservation cases, changed-membership requests, and error-path tests; inspect captured requests and SDK-generated HTTP bodies. |
| W1-R3 | Execute DeepCopy/serialization tests for the pending selection and observed generation, and local envtest persistence plus actual spec/status generation behavior. Parse both installer CRDs and prove schema equality, preserved W3 digest, unchanged other resources, repeat generation, and development IMG compatibility. |
| Parent validation instructions | The focused commands, repository suite, lint, and coverage commands complete successfully. Source inspection alone and the earlier combined-patch test result do not establish W1 acceptance. |

The existing fake/stub mechanisms provide the unit proof without real OCI or a live cluster. `make test` uses the repository's local envtest flow. Additional test cases belong in the listed existing test files. Test output and generated profiles require the applicable secret precheck before content retrieval. Live OCI calls, real-cluster E2E, and Daybreak mutation are outside the authorized validation boundary.

### Observed Evidence

The pre-repair focused tests, `make test`, `make lint`, local CRD envtest, and overall coverage (84.2%) passed on the earlier working implementation. Their logs are under `/tmp/oci-w1-logs.e9Vc5x/` and `/tmp/oci-final-validation.UyTEJ1/lint.log`. They do not prove the corrections below. Envtest required approved sandbox escalation for its existing cache. Lint's fixed temporary cache ownership was repaired to UID 1000; the same command then exited 0 without Makefile or environment-variable changes.

The implementation review reproduced F1/F2/F3 using Go test overlays in `/tmp/w1-repro.Cg2fYS/`; the main agent reran them and captured results under `/tmp/oci-review-checks.I4tPSL/`. The current and baseline comparison showed:

- F1: with unchanged ready IPs, explicitly changing Service TargetPort 80→443 and NodePort 30080→30443 left the current registrar Ready with no registration; baseline registration used 30443.
- F2: after an A Endpoints event selected A, changing B's weight to 9 registered only A; disabling A's filtering registered nothing. Both reached Ready. Baseline registration processed the updated complete spec.
- F3: a fetched Classic backend with empty IP and a desired node without InternalIP returned success without calling UpdateBackendSet. This is a stubbed incomplete-response condition; actual OCI occurrence is not established.

The baseline's non-injectable OCI Pending preflight was bypassed; its Registering path and the current handler/reconciler path used existing fake seams. No real OCI mutation occurred. Temporary overlays, logs, and inspected operational inputs passed the pinned local secret precheck. At repair start, the source versions matched the reviewed working tree.

The phase-matrix review also executed the reversed F2 ordering: Ready → B weight 9 with generation 1→2 → A Endpoints. HEAD registered A and B with the updated weight; a pending-only generation-marker candidate registered only A and reached Ready. The comparison logs `/tmp/oci-w1-repair.1uQ373/ready-head.log` and `ready-candidate.log` passed the secret precheck. This is the same F2 invariant and W1-R1 preservation requirement. It requires retaining the last applied generation in Ready, so the plan uses one `observedGeneration` field instead of the insufficient pending-only marker.

The accepted W3 source/installer select `sha256:32439187a1e481c365287f6fc88988793ff0ada55ac8ee1f8a45a6fe7783f093`. Before this repair, the CRD hash was `b3acc71be1efe933ad30cce04c062616297481f6032b05627ed71147a949403c` and installer hash was `8b89682f263b0bd9fdde5737e4b03e6b89c1fdf7a39dd020c5f794f142c148a6`. W3 identity evidence remains valid. The completed schema/resource refresh is recorded below.

Corrective validation completed on 2026-12-06 UTC. Before source correction, the behavioral regressions failed for the same-IP named-port change, B's pending weight change, A's filtering change, port name/protocol changes, and Classic's empty-IP equality. These were assertion failures, not compilation failures; `/tmp/oci-w1-repair.1uQ373/red-controller.log` and `red-adapters.log` contain the evidence. The NLB empty-IP case already passed and remains protected.

The final focused commands listed above all exited 0. `TestEndpointsHandlerRegistersAffectedBackendSet` proves M3 and both F2 event orderings through actual handler-to-Reconcile calls, including shared/distinct groups and legacy Ready state. `TestEndpointsHandlerMergesPendingWork` proves same-generation merge, conflict retry, stale-generation promotion, and Node/full dominance. `TestLBRegistrarReconciler_Reconcile`, `TestLBRegistrarReconcilerPreservesPendingWork`, and `TestLBRegistrarReconcilerPromotesStaleSelection` prove M1 and M4-M10: initial full processing, configuration failures, duplicate/overlapping events, missing generations, spec changes before and during preflight/registration, failed promotion without OCI calls, registration retry after promotion, and successful consumption. Event-filtering tests cover metadata/equivalent sets and changed IP/name/protocol; adapter/API tests cover membership, empty identities, settings preservation, pointer copying, and serialization. Exact final subtest results are in `final-matrix.log`; the focused logs are `final-focused-controller.log`, `final-focused-api-oci.log`, and `final-classic-preservation.log` in the same directory.

The final `make test`, `make lint`, `go test ./... -coverprofile=coverage.out`, and `go tool cover -func coverage.out` all exited 0. Overall coverage is **85.2%**, above the 80% requirement; lint reported `0 issues.`. An initial lint failure identified three test functions over the complexity limit. Their assertions were expressed using the already available Gomega test helpers without dropping cases, adding suppression, or changing runtime code, and the final checks passed. Evidence is in `final-make-test.log`, `final-make-lint.log`, `final-coverage-run.log`, and `final-coverage-total.log`.

The local envtest round-trip test passed against the generated CRD. It verifies optional status persistence, positive initial generation, no generation advance for status/annotation writes, a generation advance for spec writes, retention of the old observed generation, and recording the new generation through status. The command `go test ./internal/controller -run '^TestControllers$' -ginkgo.focus='round trips selection status and advances generation only for spec updates' -count=1 -v` selected and passed that one spec; its other 13 specs were intentionally skipped, while `make test` covered the full suite. The executed result is in `final-envtest-generation.log`. Logs and generated artifacts passed the exact-path secret precheck before retrieval.

The implementation agent regenerated API/CRD/installer output in `/tmp/oci-w1-repair.1uQ373/generator`. Independent fresh copies under `/tmp/oci-w1-installer-validation/` reproduced the digest installer twice with byte-identical output and successfully exercised `IMG=controller:validation`. The main agent reviewed `/tmp/oci-w1-verify-check/verify.go` and independently ran `go run /tmp/oci-w1-verify-check/verify.go /tmp/oci-w1-correction-before.ikAWIf/dist/install.yaml dist/install.yaml config/crd/bases/nodes.peppy-ratio.dev_lbregistrars.yaml docker.io/norseto/oci-lb-registrar@sha256:32439187a1e481c365287f6fc88988793ff0ada55ac8ee1f8a45a6fe7783f093 same` from the repository: exit 0, 13 documents, 2 CRDs, matching source schemas, only optional int64 `observedGeneration` added, unchanged W3 digest and other resources. Manager source and README remain byte-identical to the pre-repair snapshot. Final CRD SHA-256 is `eea9abbb488301227c8eba76a61803493dd53a2cb608b0ba4c6574fb0ee7c14c`; installer SHA-256 is `205ed6aa3c785fdcb4b5c528276e49aa95bff65914bd516fb67688dd0da13f31`.

Main-agent review covered the actual handler, selection/status lifecycle, registration grouping, provider/model and OCI adapter path, API copies, test behavior, and generated integration against W1-U1/R1-R3. F1/F2/F3 are corrected and no actionable finding remains in that bounded review. Runtime source hashes remained unchanged through final tests and generation. No real OCI mutation, real-cluster E2E, external status change, commit, or publication was performed.

The exact changed/inspected paths, command results, matrix mapping, exclusions, prechecks, and artifact versions are recorded in `/tmp/oci-w1-repair.1uQ373/inspection-manifest.json` and `/tmp/oci-w1-installer-validation/inspection-manifest.json`. Both completed records passed the secret precheck and were reviewed by the main agent. `git diff --check` passed after the final implementation and plan updates.

## Authorization, Current State, and Recovery

Implementation approval quote: "それでは、更新条件とPhaseの組合せを整理してExecPlanに反映し、W1の3件を修正・再検証してください。" (2026-12-06T23:16:37Z)

Planning review result: GO. M1-M10 maps both executed F2 orderings and F1 to the existing W1-U1/R1 contract, preserves the existing trigger and retry boundaries, and defines state, errors, and observable calls before repair. The single optional observed-generation marker uses the existing CRD status/generation mechanism and remains inside W1 API ownership; retaining it in Ready is necessary to preserve the demonstrated baseline behavior. F3 stays at the existing adapter comparison boundary. Available fake-client seams, local envtest, generators, and the established W3 digest support all planned proof. Classification remains ExecPlan: W1 owns the complete correction; the existing W3 schema handoff is sufficient and no new Strategy or user decision is needed.

Outcome confirmation quote: "レビューOKでした。クローズしてください。" (2026-12-07T22:41:56Z)

Current state: completed with human review approval. The three ACTIONABLE / AUTOFIX findings, M1-M10 invariant matrix, implementation review, executed behavioral evidence, and W3 schema handoff are accepted. At closure revision `b4a4961298f254f5b33aadb1505d61d12327d98b`, the checked runtime, API, CRD, and installer hashes match the recorded validated versions. Closure changes only planning records and their links; the existing test evidence remains applicable.

Completed material outcomes: meaningful Endpoints port updates are processed; observed generation prevents lost spec changes before or during selected work; empty Classic backend IPs cannot take the no-op path. Existing target isolation, shared-group order, settings, conflict handling, and retry ownership are preserved. The final corrected implementation has passed focused/full tests, lint, 85.2% coverage, local envtest, and installer integration checks.

Active failures or unresolved decisions: none within this repair. The actual OCI occurrence of the malformed empty-IP response remains unestablished; its adapter behavior is verified using the existing client stub. Real OCI and real-cluster E2E remain outside the approved validation boundary. The existing writable-cache execution requirements still apply.

Safe retry or rollback posture: retain selected work or a promoted full request on failure without advancing the observed generation. Missing generation markers must conservatively select full refresh, supporting objects written before the new field. Preserve W3's immutable image pin and unrelated changes. No production downgrade or rollback is authorized.

Next safe action: none within this completed workstream. Retain this plan and its evidence for traceability.
