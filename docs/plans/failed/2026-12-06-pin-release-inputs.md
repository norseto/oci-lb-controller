---
title: Pin release Actions and base images to verified immutable objects
status: failed
review_status: approved
template_version: 3.1.0
skill_version: 2.1.1
created_at: 2026-12-05T16:13:04Z
---

# Pin release Actions and base images to verified immutable objects

Parent Strategy: [Remediate the three remaining Daybreak findings](../../strategies/completed/2026-12-06-remaining-daybreak-fixes.md), workstream W2. Its review is GO, its handoff is ready, and the user approved its boundaries with "この分割と範囲を承認します。" This child was requested with "それでは、計画をまとめて作成してください。"

Disposition: cancelled by the user as Won't Fix. The original implementation procedure and acceptance criteria below are retained for traceability, not as authorization to resume. Repository lifecycle rules represent a human-confirmed cancellation as `status: failed`; this does not mean that a remediation was implemented and failed validation.

## Objective and Requirement Authority

Observable objective: release jobs and the root Dockerfile select verified immutable upstream objects while retaining the existing release behavior and supported image platforms.

Classification: ExecPlan. The two input consumers form one release-input correction inside the approved W2 boundary. No additional Strategy is needed.

| ID | Authority | Requirement | Approval or source |
| --- | --- | --- | --- |
| W2-U1 | U | Pin every third-party Action reference in the release workflow and both Dockerfile base images to verified immutable objects. | Parent U2/W2; finding `acf_c9d51ebc6416a32eaeeb6bfa56a9dd97`. |
| W2-R1 | R | Preserve release triggers, versions, image repository, platforms, permissions, credentials, build arguments and outputs, build/push then signing then Git-ref finalization, and signing of the original build-output digest. | Parent R2; `.github/workflows/tag-release.yml`; `Dockerfile`; referenced release scripts. |
| W2-R2 | R | Preserve the current Action major versions, Go version, base-image families, runtime user/entrypoint, and existing local build inputs. | Parent R2/R3; root Dockerfile and Makefile; AGENTS.md toolchain contract. |

## Scope and Existing Mechanism

Baseline: `2b66fa9b18ea63e0fe6c623dbe749108ea6fab26` in `/workspaces/oci-lb-controller`. Daybreak attempt `arp_3e11f184702fe3b6f7b870951ac53e19` produced no patch because its environment could not establish the external identities. That historical limitation does not establish this workspace's API access.

Owned deliverables are reference selection and explanatory version comments in `.github/workflows/tag-release.yml` and the root `Dockerfile`. The main agent maintains this plan. `Makefile`, `go.mod`, `hack/get-version.sh`, and `hack/tag-release.sh` are read-only dependencies. No new Action, Go dependency, release job, image publication, workflow permission, installer change, or tool-installation change belongs to W2.

The current inventory is:

| Consumer | Current reference | Intended immutable form |
| --- | --- | --- |
| Release checkout steps, two occurrences | `actions/checkout@v5` | Same upstream repository at a verified full commit SHA, with `v5` retained as a comment. |
| Buildx setup | `docker/setup-buildx-action@v4` | Verified full commit SHA for the current `v4` selection. |
| Docker login steps, two occurrences | `docker/login-action@v4` | One verified full commit SHA consistently used for both current `v4` selections. |
| Build and push | `docker/build-push-action@v7` | Verified full commit SHA for the current `v7` selection. |
| Signing-tool setup | `sigstore/cosign-installer@v3` | Verified full commit SHA for the current `v3` selection. |
| Builder base | `golang:1.26.11-alpine` | Same tag plus its verified multi-platform index digest. |
| Runtime base | `gcr.io/distroless/static:nonroot` | Same tag plus its verified multi-platform index digest. |

The build job produces tag, Git version, and digest outputs. It pushes `norseto/oci-lb-registrar` for `linux/arm64,linux/amd64` with provenance and SBOM enabled. The dependent signing job signs `needs.build-and-push.outputs.digest`, then runs the existing Git-ref finalizer. Its digest must never be replaced with a later mutable-tag lookup. The Dockerfile uses the build platform for the Go builder and cross-compiles using TARGETOS/TARGETARCH, then runs the static binary as user 65532. The Makefile's separate buildx target also supports s390x and ppc64le and pushes images; preserve its behavior and do not invoke it for local validation.

### Evidence Sources and Execution Prerequisites

Use read-only GitHub repository/ref/commit APIs for the Action identities and registry metadata for the image identities. Prefer the connected GitHub reader; the commands below are reproducible CLI equivalents. A valid-looking hash or a search result alone is insufficient. Resolve the named upstream reference, retrieve the resulting object from that same upstream, and record both identities and the observation time before editing. For base images, retain the index rather than selecting one architecture's child manifest; inspect the digest-qualified index and its platform descriptors.

Official capability references consulted through Context7 are [GitHub immutable Action references](https://docs.github.com/en/actions/reference/security/secure-use), [Docker base-image pinning](https://docs.docker.com/build/building/best-practices/#pin-base-image-versions), and [Buildx build checks and local OCI output](https://github.com/docker/buildx/blob/master/docs/reference/buildx_build.md). Resolving a mutable major tag establishes its current selection, not the historical object used by every earlier release.

The current environment has `gh` 2.106.0, actionlint 1.7.12, and cosign v3.1.6. Docker and Buildx remain unavailable. Actionlint can validate the workflow, and cosign plus read-only Registry HTTP API requests can establish index identity/platforms without Docker. The local build proof still needs a functioning Docker/Buildx installation and an OCI-export-capable builder supporting both release platforms. The documented `docker-container` driver supports the OCI exporter, whereas the `docker` driver does not. Do not silently install tools, create a builder, change environment variables, or switch execution hosts. Establish the necessary existing capabilities before dependent checks; if unavailable at execution time, report that concrete blocker and seek authorization for the required environment action. Missing capability is not a passed check.

## Change Procedure

The main agent retains requirements, this plan, review, and acceptance. After explicit implementation approval, delegate the two owned implementation files to one `implementer`. Run repository commands from the authorized checkout, with the workspace environment unchanged.

1. Check `git status --short`, the current revision, and the seven reference identities above. Recheck any changed operational files before retrieving their contents. Confirm the implementation approval and available read/build tools. Do not carry an earlier temporary combined Daybreak patch into this workstream.
2. Resolve each Action reference from its official repository and retrieve the resulting full commit object. Record a compact upstream-reference-to-commit table in this plan's observed evidence before applying any pins. The connected reader may perform the equivalent operations; the reproducible CLI resolution commands are below. Confirm both occurrences of checkout and login use their corresponding single resolved identity. Inspect the resolved Action metadata for compatibility with the existing inputs and runner; do not upgrade its major version to address an unrelated concern.
3. Inspect both current base tags and then their digest-qualified objects. Record repository, tag, index digest, and supported platform descriptors before editing the Dockerfile. Confirm coverage of `linux/amd64` and `linux/arm64` and retain the entire selected index, including its other platforms. A missing expected platform, inaccessible object, or tag that now resolves to an incompatible object is a concrete stop before selecting that replacement.
4. Replace only the verified reference values in the two owned files. Keep readable version/tag information beside full Action SHAs and in `tag@sha256:...` base references. Retain all workflow bodies, job relationships, inputs, and Dockerfile build/runtime instructions. No invented or placeholder hash may be committed or treated as a selected pin.
5. Run `actionlint .github/workflows/tag-release.yml`. Parse the original and edited workflow as YAML using a temporary checker with the repository's existing YAML dependency; normalize only the authorized `uses` replacements and confirm the remaining machine-readable structure is equal. Separately require every in-scope `uses` to contain the recorded full commit and both `FROM` references to contain the recorded index digest. These checks establish the exact artifact contract, not execution of a hosted release.
6. With the preflighted builder, run the no-push Dockerfile checks and build below. Inspect the resulting OCI index for both release platforms and image configurations for user 65532 and `/manager`. A successful check-only invocation is not proof of a successful build. A missing builder, registry read, or build dependency must be reported without switching to a single-platform pin or treating the check as complete.
7. Review the actual diff against W2-U1/R1/R2 and the recorded upstream objects. The main agent evaluates any findings and sends accepted in-scope corrections to the same implementer. Keep hosted release execution explicitly unobserved; this work does not authorize a registry push, workflow dispatch, signing operation, or Git-ref publication.

Read-only Action resolution equivalents:

```sh
gh api repos/actions/checkout/commits/v5 --jq .sha
gh api repos/docker/setup-buildx-action/commits/v4 --jq .sha
gh api repos/docker/login-action/commits/v4 --jq .sha
gh api repos/docker/build-push-action/commits/v7 --jq .sha
gh api repos/sigstore/cosign-installer/commits/v3 --jq .sha
```

For each returned SHA, use the same repository's commit endpoint with that literal SHA and record the returned identity. Image discovery commands using the currently installed cosign, without Docker:

```sh
cosign triangulate --type=digest --timeout=45s golang:1.26.11-alpine
cosign triangulate --type=digest --timeout=45s gcr.io/distroless/static:nonroot
```

For each returned digest, use HTTPS `GET /v2/name/manifests/digest` against its registry, accepting OCI image indexes and Docker manifest lists. Obtain only an anonymous pull token when challenged; keep tokens in memory and out of logs. Verify the response body's SHA-256 and `Docker-Content-Digest` against the selected digest, then parse every platform descriptor. This is the same immutable-object/platform proof previously assigned to `imagetools inspect`; it does not replace the build consumer proof. The protocol is documented in the [Registry HTTP API](https://github.com/distribution/distribution/blob/main/docs/content/spec/api.md). Cosign v3.1.6 supports the shown digest command, but marks `triangulate` deprecated for removal in v4; revalidate that command if the installed major version changes. A standard-library HTTP reader is sufficient for the registry check and requires no repository dependency or container daemon.

Dockerfile validation commands:

```sh
docker buildx inspect
docker buildx build --check --platform linux/arm64,linux/amd64 .
docker buildx build --platform linux/arm64,linux/amd64 --build-arg MODULE_PACKAGE=github.com/norseto/oci-lb-controller --build-arg GITVERSION=validation --output type=oci,dest=/tmp/oci-lb-w2-validation.oci.tar .
```

The OCI archive is temporary local validation output, not a release artifact. Confirm its path is unused before the build or select and record a fresh temporary path. No command above intentionally pushes an image, although registry reads and build-dependency downloads require network access. Do not run `make docker-buildx`, which pushes. If a commit is subsequently requested, run the repository-required `make vet`, `make test`, `make lint`, `make vulcheck`, and `make seccheck` on the final tree before committing. No commit or PR is part of this request.

## Acceptance and Evidence

### Planned Evidence

| Requirement | Proof and expected result |
| --- | --- |
| W2-U1: Action identities | Official ref resolution and full commit retrieval agree for all five distinct Actions; all seven `uses` occurrences select the recorded full SHAs. |
| W2-U1: base identities | Registry inspection of both digest-qualified indexes matches the recorded tag resolution and retains the release platform descriptors; both Dockerfile inputs select those indexes. |
| W2-R1: release contract | actionlint succeeds, and parsed workflow comparison shows no change beyond the authorized `uses` replacements. Job dependencies, permissions, original digest output/reference, signing body, and finalizer retain their exact machine-readable contract. |
| W2-R2: build consumer | Buildx checks and the local OCI export complete for both release platforms. Inspect the generated output's platform list and runtime configuration, and review unchanged build arguments and instructions. Record the available builder and tool versions. |

Only source pin syntax and the explicitly preserved machine-readable workflow structure use static assertions. Local builds exercise the Dockerfile consumer. Neither check proves GitHub-hosted signing or publication; those external effects are outside this authorization. Temporary checker code stays outside the repository and uses existing dependencies, with its exact invocation recorded before execution. Operational outputs require the applicable secret precheck before retrieval.

### Observed Evidence

The current workflow/Dockerfile inventory and original build-output-digest signing/finalization relationship were inspected at unchanged baseline `2b66fa9b18ea63e0fe6c623dbe749108ea6fab26`. During feasibility verification on 2026-12-06 UTC, after the user's tool installation, `actionlint .github/workflows/tag-release.yml` succeeded with actionlint 1.7.12. Its verbose result reported zero workflow errors; optional shellcheck and pyflakes rules were disabled because those executables were unavailable. This is not evidence that those optional analyzers ran.

The two cosign digest commands above succeeded with v3.1.6. Subsequent direct HTTPS registry reads confirmed raw SHA-256 and `Docker-Content-Digest` equality, OCI index media types, and both linux/amd64 and linux/arm64 descriptors (including the arm64/v8 variant):

| Current base tag | Observed index digest |
| --- | --- |
| `golang:1.26.11-alpine` | `sha256:ecb67f987aa1a57794c91d19ade7ae0209f2f0f5496aaef9e6ae85ddf92d02ab` |
| `gcr.io/distroless/static:nonroot` | `sha256:8ce6dd87e9823c5b48dcfb2c8604714ccb351ce59607327bcc4957448da279b5` |

The scoped temporary HTTP reader used only public manifest GETs and anonymous pull authentication, retained no token, and passed the local secret prechecks for the saved manifests before inspection. It did not download layers or execute a Dockerfile. Docker, Buildx, BuildKit, Podman, Buildah, nerdctl, crane, and skopeo were not found on PATH or via `mise which`; the checked conventional Docker/BuildKit sockets were absent and DOCKER_HOST/BUILDKIT_HOST were unset. No alternative build service was established. Exact Action commits, edited-artifact checks, and the actual two-platform build remain unverified. No implementation target or environment configuration was changed.

## Authorization, Current State, and Recovery

Implementation approval quote: Not yet provided

Planning review result: BLOCK. Parent U2/R2/R3 and the two-file write boundary remain covered. Workflow validation and immutable base-index inspection are now executable without Docker and have baseline evidence. The remaining verified blocker is the actual Dockerfile build consumer required by step 6 and W2-R2 planned evidence. Actionlint and registry inspection do not prove that build. Keep this requirement until the specified builder, or an explicitly authorized equivalent build environment, is available.

Outcome confirmation quote: "それでは、W2は Won't Fixとしてクローズしてください。" (recorded at 2026-12-06T15:56:35Z)

Current state: closed by user-directed cancellation (Won't Fix), with the external Daybreak Fix status verified and no implementation applied. W1 and W3 remain active under their existing boundaries.

Completed material outcomes: the cancellation and residual-risk decision are recorded, and the user's manual Daybreak Fix closure is verified. W2-U1 remediation was not implemented or accepted.

Reason and accepted residual risk: following the assessment that workflow/registry checks can run but the required two-platform Dockerfile build cannot run in the current workspace, the user elected not to pursue W2. The release workflow's third-party Action tags and the Dockerfile's base-image tags remain mutable and may resolve to changed upstream content without a repository change. This is a Won't Fix disposition, not a finding that the risk is absent, a false positive, or a completed remediation. No additional build environment, release dispatch, or weakened verification was authorized.

External synchronization verified at 2026-12-06T16:01:23Z: after the user reported the manual change, a status-only read of finding `acf_c9d51ebc6416a32eaeeb6bfa56a9dd97` returned the exact saved Fix `arp_3e11f184702fe3b6f7b870951ac53e19`, revision 1, with `status: wontfix`. Its separate generation metadata remains `generation_status: no_patch`, `outcome: blocked`; those fields do not override the Fix disposition. The reader does not expose a saved resolution reason, so this confirms the status only; the risk decision remains recorded in this plan. No Findings status mutation was performed.

Safe retry or rollback posture: no implementation rollback is needed because no references were edited. Reopening or resuming W2 requires a new user instruction; preserve W1/W3 work and do not create a replacement workstream automatically.

Next safe action: none for W2; closure and external status verification are complete. Reopen only on a new user instruction.
