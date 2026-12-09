---
title: Remediate the three remaining Daybreak findings
status: completed
review_status: approved
template_version: 2.1.0
skill_version: 2.1.3
created_at: 2026-12-05T15:52:02Z
---

# Remediate the three remaining Daybreak findings

## Objective and Requirement Authority

Observable objective: prevent Endpoints changes from causing unrelated OCI backend updates and make the distributed controller installation select a verified release image by digest. Preserve the existing controller, release, and development contracts outside those corrections. The user withdrew W2 (release-input pinning) as Won't Fix; its original requirement and boundary are retained below for traceability, not as active implementation work.

This Strategy defines the approved outcome boundaries for its ExecPlans. Planning was requested with: "それでは、残りの3件の修正の計画を作成してください。" The original three targets came from the six-finding review. The subsequent instruction "それでは、W2は Won't Fixとしてクローズしてください。" closes only W2 and accepts its remaining mutable-input risk. W1 and W3 retain their approved requirements, ownership, and dependency; implementation was subsequently authorized with "それでは、実行を承認します。実装してください。"

| ID | Authority | Requirement | Source |
| --- | --- | --- | --- |
| U1 | U | Correct Endpoints-triggered cross-service OCI update fanout, including needless updates when effective backend membership has not changed. | Current request and [finding acf_0f288e63397eb22835841aed7606a185](https://chatgpt.com/mcp-app/connector_openai_defense_factory/open_defense_factory#/findings/acf_0f288e63397eb22835841aed7606a185). |
| U2 | U | Withdrawn as Won't Fix by the user. Original outcome: replace mutable third-party Action and base-image selection in the release path with verified immutable references. | User closure instruction recorded below; [finding acf_c9d51ebc6416a32eaeeb6bfa56a9dd97](https://chatgpt.com/mcp-app/connector_openai_defense_factory/open_defense_factory#/findings/acf_c9d51ebc6416a32eaeeb6bfa56a9dd97). |
| U3 | U | Replace the distributed controller image's tag-only selection with the verified digest of the currently documented release, consistently in its source and generated installation manifest. | Current request and [finding acf_9e532de5c0714a8e8a7a45e24624c2b8](https://chatgpt.com/mcp-app/connector_openai_defense_factory/open_defense_factory#/findings/acf_9e532de5c0714a8e8a7a45e24624c2b8). |
| R1 | R | Preserve supported registrar configuration, legitimate membership/port/weight changes, initial and Node-triggered reconciliation, existing retry ownership, and fetched BackendSet settings, including the already implemented Classic LB TLS/persistence/connection-limit preservation. | Supplied AGENTS.md preservation rules; `api/v1alpha1/lbregistrar_types.go`; controller/provider/adapters; the existing Classic LB preservation plan and its implemented request tests. |
| R2 | R | Preserve the current release version inputs, image repository, supported build platforms, build/push then signing then Git-ref finalization order, and use of the original build-output digest for signing. Do not substitute a tag lookup in the signing job. | `.github/workflows/tag-release.yml`; `Dockerfile`; `docs/plans/completed/2026-06-06-tag-after-image-push.md`; supplied preservation rules. |
| R3 | R | Preserve installation resources and the documented installation entrypoint, and preserve the existing `IMG` input behavior of local build/deploy/installer targets. Keep the current image release and Go version series unless a change is separately approved. | `README.md`; `Makefile`; `config/default/kustomization.yaml`; `config/manager/kustomization.yaml`; `dist/install.yaml`; AGENTS.md Toolchain Versioning and preservation rules. |

The Dev Container and E2E fixes are excluded: the user marked those fixes Won't Fix. The Classic LB setting-preservation finding is already fixed and is a regression constraint, not a fourth remediation. No existing planning document's approval or lifecycle state is changed by this Strategy.

## Strategy Eligibility and Feasibility

Classification: **Strategy**. W1 and W3 remain independently valuable corrections with a shared generated-file coordination boundary. The original W2 entry is retained as a cancelled workstream; no replacement child is created.

| Workstream | Distinct outcome and standalone value | Responsibility and write boundary | Independent acceptance | Coordination boundary | Why it is not one ExecPlan phase |
| --- | --- | --- | --- | --- | --- |
| W1: Bound Endpoints reconciliation | An Endpoints event updates only affected backend targets, and unchanged membership does not cause a cloud update. This reduces unrelated controller and OCI work. | Existing controller handlers/reconciler, API status and generated schema if necessary, both OCI adapters, and directly related tests. Only CRD schema portions of `dist/install.yaml`. | Executed event/reconciliation tests and captured OCI requests prove isolation and preservation of legitimate updates. | Any changed CRD schema must survive W3's final installer generation. | Runtime correctness can be accepted without changing release or installation image references. |
| W2: Pin release inputs | Release Actions and base images no longer depend on mutable reference resolution. | `.github/workflows/tag-release.yml` and root `Dockerfile`. | Official reference-resolution evidence, workflow validation, and build-consumer checks establish valid pins while preserving R2. | W3 relies on the existing signed-release provenance contract; W2 does not introduce a new digest producer for W3. | Release input integrity can be accepted without W1 or W3. |
| W3: Pin the distributed image | The documented installer selects the verified image content for its release. | `config/manager/kustomization.yaml`, controller-image portions of `dist/install.yaml`, and the installation/generation instructions in `README.md`. | The existing installer producer emits the verified controller digest and preserves the other installation resources. | Final generation consumes the current CRD inputs, including accepted W1 changes. | Installer image identity can be accepted against the existing published release without waiting for a newly pinned release build. |

Coordination benefit: W1 and W3 both affect `dist/install.yaml`; uncoordinated generation can discard a schema change or restore a mutable image. The parent owns their integration order and the shared preservation checks. It also keeps W2's release-input correction separate from W3's consumption of an already published image, avoiding an unnecessary release-workflow redesign.

### Verified Planning Baseline

- Repository: `/workspaces/oci-lb-controller`, clean `main` at `2b66fa9b18ea63e0fe6c623dbe749108ea6fab26` when inspected.
- `EndpointsHandler.Update` forwards every observed update to its change handler. That handler changes the whole registrar phase; `registerMultipleServices` iterates all configured services. Both cloud adapters currently construct an update after fetching the BackendSet without a membership-equality short circuit.
- The Classic adapter already preserves SSL, both persistence configurations, and `BackendMaxConnections`. The previous verification executed its seven preservation cases successfully.
- Saved W1 fix `arp_2d89043c235f424e95956965365d8e51`, revision 1, is a candidate implementation, not an accepted patch. Previous temporary-copy validation found three `SA1019` diagnostics in its additions to `internal/controller/endpoints_handler.go` at lines 65, 66, and 93. That validation combined three saved fixes, including the now-excluded Dev Container and E2E changes; its passing tests and 82.6% coverage are not independent acceptance evidence for W1.
- The release workflow selects checkout `@v5`, Buildx setup `@v4`, Docker login `@v4`, build-push `@v7`, and cosign installer `@v3`. Its platforms are `linux/arm64,linux/amd64`. The Dockerfile selects `golang:1.26.11-alpine` and `gcr.io/distroless/static:nonroot`. These are the reference identities to preserve while resolving immutable objects.
- The release workflow passes the build step's digest to the dependent signing job, signs that digest, and then invokes `hack/tag-release.sh`. It does not update the installation manifest with that digest. The referenced release scripts read `version.go` and manage Git refs; they do not update the installation image references.
- `Makefile` defaults `IMG` to `controller:latest`. `build-installer` generates CRD output, changes the manager image through the existing Kustomize command, and appends the default deployment resources. Running it can change both the manager kustomization and `dist/install.yaml`.
- The currently distributed controller image is `docker.io/norseto/oci-lb-registrar:v0.7.0-alpha.18`. `README.md` directs users to apply `dist/install.yaml`.
- Daybreak currently reports W1's fix as ready and the W2/W3 fix attempts as blocked without a diff. These are fix-generation states, not completed remediation or successful validation.

Official references consulted through Context7 establish the proposed capabilities: [GitHub Action full-commit pinning](https://docs.github.com/en/actions/reference/security/secure-use), [Docker base-image digest pinning](https://docs.docker.com/build/building/best-practices/#pin-base-image-versions), [image/index digest semantics](https://docs.docker.com/dhi/explore/security/digests/), and [Kustomize image digests](https://kubectl.docs.kubernetes.io/references/kustomize/kustomization/images). The local Kustomize binary's help also shows digest input, but its version output is `(devel)`, so equivalence to the Makefile's declared v5.3.0 has not been established. Executing the producer in a disposable copy remains required child evidence.

## Workstreams and Boundaries

### W1: Bound Endpoints Reconciliation

Primary outcome: U1 with R1 preserved across event handling, pending state, service selection, desired backend construction, and OCI updates.

Owned implementation paths are `internal/controller/endpoints_handler.go`, `internal/controller/node_handler.go`, `internal/controller/lbregistrar_controller.go`, the two existing OCI adapter files, and their directly related tests. If persisted target selection is needed, the same child owns `api/v1alpha1/lbregistrar_types.go`, its tests, generated DeepCopy code, `config/crd/bases/nodes.peppy-ratio.dev_lbregistrars.yaml`, and the corresponding CRD sections in `dist/install.yaml`.

The child evaluates the saved fix against the current contracts before adopting any hunks. It owns the choice of the smallest complete implementation, including whether additional status is necessary. The parent does not prescribe a new scheduler, rate limiter, cache, or separate coordination service. Preserve the existing Endpoints interface; an EndpointSlice migration is not required to correct the reported fanout or the candidate's lint failures.

The review boundary includes repeated events while work is pending, Node-triggered full reconciliation, registration failure/retry, and status copies/serialization where target selection is persisted. These paths already participate in reconciliation and can otherwise cause selected work to be lost or unrelated work to be reintroduced. Service identity must not silently replace the existing effective backend-target semantics.

Child instruction: "Create one ExecPlan for W1 satisfying U1 and R1, limited to the owned runtime/API/schema paths and tests. Evaluate saved fix revision 1, resolve its concrete lint failures, and define executed proof of target isolation, no-op suppression, valid updates, and preserved BackendSet settings. Preserve the current image references in generated manifests for the W3 handoff."

### W2: Pin Release Inputs — Cancelled (Won't Fix)

The user cancelled this workstream. Its [closed ExecPlan](../../plans/failed/2026-12-06-pin-release-inputs.md) records the decision, residual risk, and verified external Fix status `wontfix`. The following original boundary and child instruction are historical only.

Primary outcome: U2 with R2 and the applicable version constraints in R3 preserved.

The child inventories every third-party `uses` reference in the release workflow and both `FROM` inputs in the root Dockerfile. It resolves the currently selected upstream references to full Action commits and verified image digests. Image evidence must cover the platform set already built by this workflow. Record the upstream repository/reference and the resolved object; do not invent a SHA, select an unrelated fork, or substitute a single-platform digest for the existing multi-platform input.

The change boundary is reference selection in the two owned files. Existing job outputs, permissions, credentials, build arguments, signing, Git-tag creation, and release-branch behavior retain their present contracts. Changing Action major versions, Go versions, base-image family, image repository, or release sequencing requires a separate decision if it proves necessary.

Child instruction: "Create one ExecPlan for W2 satisfying U2/R2 and applicable R3, owning only release Action pins and root Dockerfile base-image pins. Define how to obtain and verify exact upstream objects and validate their consumers while preserving the existing build/sign/finalize lifecycle."

### W3: Pin the Distributed Controller Image

Primary outcome: U3 with R3 preserved.

The child obtains the digest of the currently documented release and verifies the available signing/provenance evidence against the existing release workflow and image repository. It keeps the release identity and supported platforms consistent and updates the manager image source plus generated distribution together. An unavailable image or unverifiable signature is an unresolved input, not permission to guess a digest, use a different release, or report success.

Use the existing `build-installer`/Kustomize path with an explicit verified digest input for the distributed artifact. Preserve the target's existing arbitrary `IMG` input and development defaults. The documentation explains the digest-bearing input needed when regenerating the distributed installer. This correction does not add an admission controller, mandatory consumer-side signature policy, automatic release commit, new publication job, or a requirement to have an image digest before an image is published.

The `.github/workflows/tag-release.yml` producer belongs to W2; W3 reads its existing provenance contract. `Makefile` is a read/execute dependency, not an authorized rewrite target. If its existing consumer cannot preserve the desired digest, return the concrete incompatibility before widening W3's boundary.

Child instruction: "Create one ExecPlan for W3 satisfying U3/R3, owning the manager image reference, generated installer image, and their README instructions. Verify the currently documented release digest and signing evidence, exercise the existing installer producer with that digest, and preserve W1's accepted CRD schema and existing developer IMG behavior."

## Dependencies and Coordination

W2 is cancelled and supplies no output to W1 or W3. W3 consumes the existing published image and its established signing contract; cancelling W2 does not remove a predecessor input, require a new release, or change either active child's procedure or acceptance.

W1's schema output is consumed by the `build-installer` procedure used for W3's final artifact. The outputs are the current API/CRD definition and its generated schema; the consumer is the existing Kustomize assembly of `dist/install.yaml`. The main agent serializes edits to that shared file: integrate W1's accepted schema first, then perform W3's final regeneration from that integrated tree. W3 may perform its read-only provenance work and independent validation earlier. No simultaneous ownership of the generated file is handed to two implementation agents.

After final generation, inspect the produced YAML semantically: all intended CRD documents retain the current schema, the controller Deployment uses the verified digest, and the remaining resources preserve their existing meaning. W1 must not revert an accepted W3 image pin if integration is later revisited. A changed schema output or generation procedure requires reassessing this consumer and its evidence before further integration.

## Fulfillment and Evidence

The following acceptance contract governs the authorized child implementation. Observed results are recorded in the child ExecPlans and the current-state record below.

| Outcome | Completion condition | Required evidence and timing |
| --- | --- | --- |
| U1 / R1 | Metadata-only changes do not initiate unnecessary reconciliation; a relevant Endpoints change does not update unrelated backend targets; unchanged effective membership does not issue `UpdateBackendSet`; legitimate changes still reconcile. | Execute handler/reconciler tests through the existing fake clients and capture the adapter calls/requests. Exercise both Classic LB and NLB, changed IP/port/weight, removal, pending work, and Node-triggered full work. For NLB no-op cases, verify that no update or consequent WorkRequest polling occurs. If target selection is persisted, exercise its copy/serialization and the actual CRD consumer. Required before accepting W1. |
| R1 preservation | Existing service modes, BackendSet settings, and error/retry ownership survive W1. | Run scoped controller/API/OCI tests and the existing Classic LB setting-preservation tests. Inspect executed SDK request serialization. Review the complete changed event-to-cloud flow, not only the saved diff. Required before accepting W1. |
| U2 / R2 | U2 is cancelled as Won't Fix; no pinning or build acceptance is claimed. Existing release behavior remains unchanged. | The exact user cancellation and accepted mutable-input risk are recorded in the closed W2 ExecPlan. A saved-Fix readback confirmed `status: wontfix` at 2026-12-06T16:01:23Z; no Findings status is substituted. |
| U3 / R3 | The manager source and produced installer select the same verified release digest without changing the installed resource contracts. | Establish image identity and signing/provenance evidence before selecting the pin. In a disposable copy, execute the existing installer producer with the verified digest input; parse its output and verify the controller image and preserved resources. Confirm regeneration does not reset W1's schema. Required before accepting W3 and integrated artifacts. |
| Integrated outcome | Active outcomes U1 and U3 hold in the combined tree, while R1-R3 and the Won't Fix decisions remain intact. U2 is not reported as remediated. | Main-agent review of actual W1/W3 changes, each active child's executed proof, and final generated artifacts. W2 and the excluded Dev Container/E2E fixes must not be implemented under this remaining scope. |

Validation instructions derive from repository AGENTS.md and the supplied Evidence and Scope rules. From the authorized checkout, W1 uses the existing Go test paths, `make test`, and `make lint`; the latter must no longer report the candidate's three `SA1019` diagnostics. Generate and inspect overall coverage using the repository-prescribed commands and require at least 80%. Before a subsequently requested commit, run `make vet`, `make test`, `make lint`, `make vulcheck`, and `make seccheck` on the affected final tree. Do not report omitted or unavailable checks as passed, and do not fix unrelated findings under these workstreams.

Each child specifies exact executable commands and available tools for its proofs. Upstream object identities and implementation test results are evidence produced during implementation; they are not prerequisites for creating this Strategy. They must nevertheless be available before accepting the corresponding pins or outcome. No live OCI update, cluster deployment, registry push, release dispatch, or Daybreak status mutation is required by this planning request.

## Authorization, Current State, and Recovery

Original Strategy approval quote: "この分割と範囲を承認します。" (2026-12-05T16:11:27Z)

Strategy approval quote: "それでは、W2は Won't Fixとしてクローズしてください。" (recorded at 2026-12-06T15:56:35Z). This explicit amendment cancels W2 only; the original approval continues to apply to unchanged W1/W3 boundaries.

Planning review result: GO for the remaining W1/W3 boundaries. The explicit W2 cancellation removes an independent outcome, not an input consumed by either active child. Their target paths, requirement-to-proof mappings, preserved contracts, and W1-before-W3 final-generation handoff remain unchanged. W2's residual risk is accepted by user direction, not counted as a successful remediation. No new workstream, environment action, or implementation approval is inferred.

Outcome confirmation quote: "レビューOKでした。クローズしてください。" (2026-12-07T22:41:56Z)

Child handoff state: [W1](../../plans/completed/2026-12-06-bound-endpoints-reconciliation.md) and [W3](../../plans/completed/2026-12-06-pin-distributed-controller-image.md) completed with human review approval; W2 remains closed as Won't Fix by user direction.

Current state: completed with human review approval of W1, W3, and their integrated outcome. W1's M1-M10 matrix, three corrections, behavioral review, and schema handoff are complete under W1-U1/R1-R3. W3's verified image pin and refreshed generation proof are accepted. Closure revision is `b4a4961298f254f5b33aadb1505d61d12327d98b`; checked implementation and generated-artifact hashes match the validated versions. W2 remains closed in `docs/plans/failed/`, with external Won't Fix status previously verified.

Completed material outcomes: W1 preserves meaningful Endpoints port changes and spec changes before/during selected work, rejects empty-IP no-op equality, and retains target isolation, group order, settings, and retry behavior. W3 pins the existing verified release digest and documents regeneration. Final focused regressions, `make test`, local CRD generation/status envtest, `make lint`, and coverage checks passed; overall coverage is 85.2%. Parsed final output contains 13 documents with both CRDs equal to the repaired source, only the new W1 observed-generation schema added, and the existing image and all other resources preserved. Digest regeneration is stable and development IMG generation passed. W2's cancellation and the Dev Container/E2E Won't Fix dispositions remain intact. No commit, deployment, publication, or external status change occurred.

Unresolved evidence: none within the authorized W1 correction and W3 integration checks. Real OCI mutation, real-cluster E2E, and independent build-provenance attestation verification remain outside the active requirements. The malformed OCI empty-IP condition is covered by a client stub; actual occurrence is not claimed. W2's missing build evidence remains historical in its closed plan.

Failure or retry posture: retain existing references until their replacement objects are verified; preserve local reviewed work when an external read fails. Keep workstream changes separable, and do not publish or deploy partial remediation as an accepted result. If a verified incompatibility requires different versions, altered release timing, broader ownership, or changed existing behavior, return that specific decision to the user before revising the material contract.

Next safe action: none within this completed Strategy. Retain the completed W1/W3 evidence and W2's cancellation record for traceability.
