---
title: Pin the distributed controller image to a verified release digest
status: completed
review_status: approved
template_version: 3.1.0
skill_version: 2.1.1
created_at: 2026-12-05T16:13:04Z
---

# Pin the distributed controller image to a verified release digest

Parent Strategy: [Remediate the three remaining Daybreak findings](../../strategies/completed/2026-12-06-remaining-daybreak-fixes.md), workstream W3. Its review is GO, its handoff is ready, and the user approved its boundaries with "この分割と範囲を承認します。" This child was requested with "それでは、計画をまとめて作成してください。"

## Objective and Requirement Authority

Observable objective: the manager image source and the generated public installer select the same verified digest of the currently documented controller release, and the existing installer producer preserves that selection when invoked with the documented input.

Classification: ExecPlan. Verification, source selection, installer generation, and regeneration instructions form one distribution outcome within approved W3. No additional Strategy is needed.

| ID | Authority | Requirement | Approval or source |
| --- | --- | --- | --- |
| W3-U1 | U | Pin the currently documented release image consistently in the manager source and generated installer after verifying its registry identity and available signing/provenance evidence. | Parent U3/W3; finding `acf_9e532de5c0714a8e8a7a45e24624c2b8`. |
| W3-R1 | R | Preserve the release version, repository, supported platforms, installation resources, and documented `kubectl apply -f dist/install.yaml` entrypoint. | Parent R3; manager kustomization, existing installer, README. |
| W3-R2 | R | Preserve arbitrary `IMG` inputs and development defaults in the existing local build/deploy/installer targets. Document the explicit verified digest input for distributed installer regeneration without rewriting the Makefile. | Parent R3 and W3 ownership; Makefile `IMG` and `build-installer` behavior. |
| W3-R3 | R | Preserve W1's accepted API/CRD schema in every corresponding generated installer document; perform final generation after W1's schema integration. | Parent shared-manifest dependency and handoff contract. |

## Scope and Existing Mechanism

Baseline: `2b66fa9b18ea63e0fe6c623dbe749108ea6fab26` in `/workspaces/oci-lb-controller`, subsequently including W1's accepted schema before final generation. Daybreak attempt `arp_e9b8c101e08227b9bbf8eb77ec988f27` produced no patch because it could not obtain the necessary external image evidence.

Owned deliverables are `config/manager/kustomization.yaml` image selection, the controller image portions of `dist/install.yaml`, and directly related regeneration instructions in `README.md`. The main agent owns this plan and serializes access to the shared installer. Read/execute dependencies are `Makefile`, `config/manager/manager.yaml`, `config/default/kustomization.yaml`, the CRD source/kustomization, and the existing release workflow and its referenced version/ref scripts. W3 does not own those dependencies.

The manager source and installer currently select `docker.io/norseto/oci-lb-registrar:v0.7.0-alpha.18`. `make build-installer` runs CRD/deep-copy generation, emits the CRD, sets the manager image in place through Kustomize using `IMG`, and appends the default resources. The current default resources include the CRD again. Preserve the existing document structure and all CRD copies; deduplicating the installer is outside this correction. The target defaults `IMG` to `controller:latest`, so a bare regeneration may intentionally replace a distribution pin with a development image. Keep that behavior; document the explicit verified digest argument for generating the distributed artifact.

The release workflow builds `linux/arm64,linux/amd64`, pushes to `norseto/oci-lb-registrar`, and signs its original output digest with keyless cosign before Git-ref finalization. W3 consumes the already published release. It does not require a W2 release, trigger a rebuild, modify publishing, add an admission policy, enforce signatures at cluster admission, or require a digest before publication. Dev Container/E2E fixes and Daybreak status changes remain excluded.

### Image Identity and Execution Prerequisites

Treat tag resolution as discovery. Before selecting a pin, obtain the release tag's commit and the corresponding trusted workflow source from GitHub. Use the available release-run metadata and provenance to establish the expected signing workflow/ref and OIDC issuer. The expected workflow path is `.github/workflows/tag-release.yml` in `norseto/oci-lb-controller`; the expected issuer is `https://token.actions.githubusercontent.com`. Establish the allowed repository, workflow, and refs independently from trusted GitHub source; an unverified image certificate alone cannot define what to trust. The current workflow allows main and release branches; do not assume that the historical release used main without evidence. A retained successful workflow run is useful evidence, but its availability is not a separate retention requirement: other verified release evidence may establish the same identity.

Resolve the public image tag to an index digest, inspect that digest-qualified index and its platform descriptors, and verify its signature against the independently established exact identity and issuer. Correlate the verified subject digest and any available provenance with the release commit/run. If available evidence contradicts that mapping or cannot identify the intended release, stop before editing the pin; do not use an unrelated image, accept an unverifiable certificate, or relax verification to make it pass. Absence of optional provenance is recorded accurately rather than inventing a new attestation requirement, but successful signature and release-identity verification remain required by the parent.

Official capability references consulted through Context7 are [Kustomize image digests](https://kubectl.docs.kubernetes.io/references/kustomize/kustomization/images), [cosign identity and issuer verification](https://docs.sigstore.dev/cosign/verifying/verify/), and [Docker index digest semantics](https://docs.docker.com/dhi/explore/security/digests/).

The current environment has cosign v3.1.6 and `gh` 2.106.0; connected GitHub reads and direct public-registry reads work. Docker/Buildx is not needed for this workstream: cosign resolves the tag and verifies its signature directly, and HTTPS Registry API requests retrieve the immutable index for digest/platform checks. The repository's `bin/kustomize-v5.3.0` is executable and reports `(devel)`; its actual digest and development-tag handling has now been exercised successfully without substituting the global binary. Full installer generation still belongs to implementation and the W1 handoff. Cosign needs writable access to its public trust cache under `/home/vscode/.sigstore`; approved sandbox escalation resolved that restriction without changing environment variables. Do not install tools, alter the environment, switch hosts, or bypass verification without authorization.

## Change Procedure

The main agent retains the contract, this plan, review, and shared-file acceptance. After explicit implementation approval, delegate only the owned implementation paths to one `implementer`. Run commands in the authorized checkout or its recorded disposable validation copy using the workspace environment.

1. Check the current revision and worktree, the documented image release, and implementation approval. Establish a bounded manifest and prechecks for any additional operational inputs or downloaded evidence. Confirm available registry, GitHub, signature-verification, and generation tools. Keep the current image reference until its replacement is verified.
2. Read the official GitHub release tag/ref and peel annotated tags if necessary. Retrieve its commit, workflow source, and available matching run metadata using the connected GitHub reader, or equivalent read-only GitHub API calls. Record the trusted workflow/ref policy, image repository, expected signer identity, and which evidence establishes them. Use available successful-run metadata or verified release provenance to corroborate the mapping; report missing evidence without treating run retention itself as a new requirement. Do not use the current repository HEAD as evidence of what the historical image contains.
3. Resolve `docker.io/norseto/oci-lb-registrar:v0.7.0-alpha.18`, then inspect the returned immutable index and verify its signature using the expected identity from step 2. Record the exact digest, platform descriptors, issuer, identity, successful verification, and provenance assessment before changing source image selection. Resolve and report mismatched/missing evidence without guessing hashes or selecting a newer release. Concrete invocation arguments derived from these reads must be recorded before use.
4. In a disposable copy, exercise the existing producer using the full verified digest-qualified image as the explicit `IMG` command argument. Inspect its resulting manager source and parsed installer. The manager image must retain the expected repository and digest, and the installer controller image must select that exact immutable object. Do not repair a producer incompatibility by modifying the Makefile under W3; return that bounded decision if it occurs.
5. Coordinate final generation with the main agent: integrate W1's accepted API/CRD output first and then create a fresh disposable copy of that integrated tree. Run `make build-installer` with the recorded verified `IMG` again. Carry back only the owned manager-image and installer-image changes, preserving all accepted CRD output. Do not hand simultaneous writes to `dist/install.yaml` to W1 and W3 agents. Read-only provenance work and the independent producer check may precede this integration.
6. Update README regeneration instructions with the actual verified release reference and the exact successful `make build-installer IMG=...` command. Explain that selecting a future release requires obtaining and verifying that release's published digest before regenerating the distributed artifact. Preserve the installation entrypoint and arbitrary development `IMG` behavior. Do not add a new release job, an automatic repository commit, or a new enforced consumer policy.
7. Execute the producer twice with the verified digest and compare parsed results. In a separate disposable copy, run the development override command below and confirm its resulting Deployment uses that requested image. Compare all generated documents against the integrated baseline, allowing only the expected controller image difference; verify each CRD document against W1's accepted schema. Inspect all generator output before carrying back authorized changes. The main agent reviews actual source/generated changes and evidence against W3-U1/R1-R3; accepted in-scope corrections go to the same implementer.

Initial read-only registry discovery using the installed cosign, without Docker:

```sh
cosign triangulate --type=digest --timeout=45s docker.io/norseto/oci-lb-registrar:v0.7.0-alpha.18
```

Retrieve the returned immutable index through HTTPS `GET /v2/norseto/oci-lb-registrar/manifests/digest` at `registry-1.docker.io`, accepting OCI indexes and Docker manifest lists. When challenged, obtain only an anonymous pull token from the verified Docker Hub authentication realm and keep it in memory, outside logs. Compare the raw response SHA-256 and `Docker-Content-Digest` with the selected digest, then inspect the platform descriptors. A standard-library HTTP reader can perform this check without a daemon or new repository dependency; see the [Registry HTTP API](https://github.com/distribution/distribution/blob/main/docs/content/spec/api.md). Cosign v3.1.6 supports the shown digest command but deprecates `triangulate` for removal in v4, so revalidate this invocation if the major version changes.

Use `cosign verify` with the literal immutable image reference, the exact independently established workflow URI, and issuer. The existing release identity has now been established, allowing this concrete command:

```sh
cosign verify --timeout=45s --certificate-identity=https://github.com/norseto/oci-lb-controller/.github/workflows/tag-release.yml@refs/heads/main --certificate-oidc-issuer=https://token.actions.githubusercontent.com docker.io/norseto/oci-lb-registrar@sha256:32439187a1e481c365287f6fc88988793ff0ada55ac8ee1f8a45a6fe7783f093
```

Keep signature, certificate, and transparency checks enabled. A different release would require independently establishing its own identity; the current value must not be generalized to an unverified image. Tool availability or CLI help alone is not signature evidence.

For final digest generation after W1's schema handoff, the resolved command is `make build-installer IMG=docker.io/norseto/oci-lb-registrar@sha256:32439187a1e481c365287f6fc88988793ff0ada55ac8ee1f8a45a6fe7783f093`. Execute it in the recorded disposable integrated copy. This uses the Makefile's existing input interface, not an environment override. The independent development override check is:

```sh
make build-installer IMG=controller:validation
```

Execute that override only in its own disposable copy and never copy its development image output into the distribution. Use a temporary semantic YAML checker with the repository's existing YAML dependency to enumerate all documents and inspect Deployment container images and every CRD schema. Record its exact invocation and assertions before running it; no new repository dependency or permanent validation gate is required. Parse the actual produced bytes, rather than searching source text for expected strings. Capture and precheck generated output before reading it. No cluster deployment, image push, signing operation, workflow dispatch, or Git-ref mutation is authorized.

If a commit is subsequently requested, run the repository-required `make vet`, `make test`, `make lint`, `make vulcheck`, and `make seccheck` on the final integrated tree before committing. No commit or PR is requested here.

## Acceptance and Evidence

### Planned Evidence

| Requirement | Proof and expected result |
| --- | --- |
| W3-U1: release identity | The published tag resolves to the recorded index; signature verification succeeds against independently established exact workflow identity and issuer. Available release commit/run metadata and verified provenance agree with the selected object; missing optional evidence is explicitly recorded. |
| W3-U1 / W3-R1: platform and source selection | Digest-qualified registry metadata retains the release platforms. The generated manager source and Deployment both resolve to that verified digest in the existing image repository. No different release or single-platform child manifest is substituted. |
| W3-R1 / W3-R3: generated resources | Execute the existing producer after W1 integration. Parse every output document: resources preserve their integrated baseline meaning except for the controller image, and all CRD copies preserve the accepted schema. The documented installation entrypoint is unchanged. |
| W3-R2: producer contract | Two verified-digest generations retain the same semantic output. A separate executed `IMG=controller:validation` generation uses that exact requested development image, while the Makefile/default input contract remains unchanged. |
| W3-R2: instructions | Execute the actual regeneration command recorded in README in the disposable copy and inspect its output; it reproduces the verified distribution image. |

Registry and signature reads establish identity; executed Kustomize/Make output establishes consumer compatibility. Neither source text inspection nor an unverified tag lookup substitutes for those proofs. A live Kubernetes apply is unnecessary to prove this image-selection correction and is not authorized by the planning request.

### Observed Evidence

Feasibility verification on 2026-12-06 UTC, after the user's tool installation, established the following at unchanged implementation baseline `2b66fa9b18ea63e0fe6c623dbe749108ea6fab26`:

- Official GitHub reads resolved annotated tag `v0.7.0-alpha.18` through tag object `4987b0167053f78372e6c65759f93fa2079d941e` to that commit. [Successful release run 42971211357](https://github.com/norseto/oci-lb-controller/actions/runs/42971211357) independently confirmed `.github/workflows/tag-release.yml`, a push on main, and the same head SHA. Its workflow source is the inspected baseline source.
- The cosign digest command above resolved the published tag to `sha256:32439187a1e481c365287f6fc88988793ff0ada55ac8ee1f8a45a6fe7783f093`. Direct HTTPS retrieval of that immutable index confirmed both its raw SHA-256 and `Docker-Content-Digest`, OCI index media type, and linux/amd64 plus linux/arm64 descriptors. No layer download or Docker daemon was used.
- The exact `cosign verify` command above succeeded. Its verified payload identifies the expected repository/digest, issuer `https://token.actions.githubusercontent.com`, workflow subject ending in `tag-release.yml@refs/heads/main`, workflow SHA matching the release tag, and push trigger. Certificate, claims, and bundled transparency evidence passed. Separate build-provenance attestations were not inspected; the verified certificate claims and successful release run establish the release mapping without claiming that optional check ran.
- The initial signature command failed because the filesystem sandbox could not create `/home/vscode/.sigstore`. The identical command succeeded with approved sandbox escalation and no environment-variable changes. Completed command outputs and saved registry manifests passed the local secret precheck before retrieval.
- `make -n build-installer` confirmed the existing controller-gen/Kustomize command sequence without a Docker invocation. This is command discovery, not execution of the full producer. The Makefile-selected controller-gen and Kustomize executables exist; Kustomize still reports `(devel)`.
- In `/tmp/oci-manager-kustomize.qImhRq/digest` and `/tmp/oci-manager-kustomize.qImhRq/tag`, copies of only the manager kustomization and its Deployment were processed with the existing `/workspaces/oci-lb-controller/bin/kustomize-v5.3.0`. `edit set image controller=` with the verified digest and, separately, `controller:validation`, followed by `build . > deployment.yaml`, succeeded in both copies. The generated Deployment images exactly matched their respective requested inputs. Input/output prechecks were NO_MATCH, and the repository originals remained unchanged.

These results prove the replacement registry/signature path and the existing Kustomize image consumer can execute with the current tools. They do not claim full `make build-installer` execution, W1-integrated schema preservation, repeated final regeneration, or completed image remediation. No manager, installer, or README implementation change was made.

Implementation evidence recorded at 2026-12-06T16:21:25Z:

- The independently verified release digest recorded above is now selected by `config/manager/kustomization.yaml` and the controller Deployment in `dist/install.yaml`. `README.md` records the exact successful digest-qualified `make build-installer` command, future-release verification, and the existing development input behavior. The installation entrypoint is preserved.
- A baseline-only producer check in `/tmp/oci-lb-installer.m1K5RO/repo` succeeded before the W1 handoff and preserved all 13 parsed documents except the image. Final generation used fresh copies of the accepted W1 tree under `/tmp/oci-w3-verify.7idOXg/`. In its `digest` copy, the documented digest command exited 0 twice with byte-identical installer and manager-source output. Its separate `development` copy passed `make build-installer IMG=controller:validation`; its `default` copy passed bare `make build-installer` and produced `controller:latest`. No Makefile or tool selection was changed.
- The temporary Go checker `/tmp/oci-w3-verify.7idOXg/compare.go` uses the existing Kubernetes YAML dependency to parse all documents. Every producer output and the integrated repository output passed: 13 resources, exactly 2 CRDs, every CRD version schema equal to the accepted W1 source, manager source resolving to the requested image, and all other fields equal to the pre-W3 integrated baseline. The two digest generations were also compared byte-for-byte. The main agent inspected the checker and independently executed the integrated comparison successfully.
- Commands, working directories, exits, and checked artifact paths are recorded in `/tmp/oci-w3-verify.7idOXg/inspection-manifest.json`. The integrated result is in `/tmp/oci-w3-verify.7idOXg/semantic-integrated.log`. Outputs passed the pinned local secret precheck before retrieval. All disposable producer invocations emitted the Makefile's `git describe` diagnostic because those copies lack `.git`; each producer target itself completed successfully with exit 0.
- Main-agent review of the actual source/installer/README changes found no remaining actionable finding. `git diff --check` passed. The accepted W1 CRD SHA-256 remains `b3acc71be1efe933ad30cce04c062616297481f6032b05627ed71147a949403c`; the final installer SHA-256 is `8b89682f263b0bd9fdde5737e4b03e6b89c1fdf7a39dd020c5f794f142c148a6`. The W1 test/lint/84.2% coverage evidence remains applicable because W3 changes no Go code. No deployment or publication occurred, and no independent build-provenance attestation verification is claimed.

After the user-authorized W1 correction, the installer/schema proof was refreshed using the same verified release digest. Fresh copies under `/tmp/oci-w1-installer-validation/` executed digest generation twice with byte-identical output and a separate `IMG=controller:validation` generation; all targets exited 0. The semantic checker `/tmp/oci-w1-verify-check/verify.go` verified 13 documents and 2 CRDs, source-schema equality, and only the additive optional int64 `status.observedGeneration` change from `/tmp/oci-w1-correction-before.ikAWIf/dist/install.yaml`. The digest and all other resources are preserved. The main agent inspected that checker and independently ran the final repository comparison successfully. README and manager source are byte-identical to the pre-repair snapshot. Final CRD SHA-256 is `eea9abbb488301227c8eba76a61803493dd53a2cb608b0ba4c6574fb0ee7c14c`; installer SHA-256 is `205ed6aa3c785fdcb4b5c528276e49aa95bff65914bd516fb67688dd0da13f31`. These hashes supersede the earlier integrated hashes above. The final W1 suite/lint and 85.2% coverage evidence are recorded in its plan. Exact-path secret checks passed. Fresh copies again emitted the recorded missing-`.git` diagnostic without failing the producer.

Exact producer/checker invocations, working directories, exits, checked paths and versions are recorded in `/tmp/oci-w1-installer-validation/inspection-manifest.json`; the completed record passed the secret precheck and main-agent review.

## Authorization, Current State, and Recovery

Implementation approval quote: "それでは、実行を承認します。実装してください。" (2026-12-06T16:02:34Z)

Planning review result: GO. The user-requested alternative uses cosign plus read-only Registry API inspection in place of Docker-based metadata inspection, preserving the same identity, platform, signature, and source/generated-image proof. Those read paths and the existing Kustomize digest/development-image consumer now have executed evidence. No new tool installation, write boundary, publication action, or weakened acceptance condition is required. Full installer generation and W1-integrated schema checks remain correctly assigned to implementation after the existing handoff.

Outcome confirmation quote: "レビューOKでした。クローズしてください。" (2026-12-07T22:41:56Z)

Current state: completed with human review approval. W3 image identity and selection, repaired W1 schema preservation, repeated generation, and development-image checks are accepted. At closure revision `b4a4961298f254f5b33aadb1505d61d12327d98b`, the CRD and installer hashes match the recorded validated versions. Closure changes only planning records and their links.

Completed material outcomes: W3-U1 and W3-R1/R2/R3 have verified identity, executed producer, preservation, repeat-generation, and development-input evidence. The source, generated installer, and documented regeneration command select the same current release digest.

Active failures or unresolved decisions: none in the W3 implementation. The Makefile-selected Kustomize's declared-version identity remains unconfirmed, while its actual full-producer digest/default/development behavior passed. The recorded cosign cache permission requirement and disposable-copy Git diagnostic are execution limitations, not unresolved image or generation failures. Separate build-provenance attestations were not inspected, as recorded in the identity evidence.

Safe retry or rollback posture: retain the existing image until verification succeeds. Failed generation or development-override output stays in its disposable copy. Preserve W1 schema changes and unrelated resources during retry or any authorized rollback of W3 image/README hunks. Clean up only temporary outputs created for this workstream. No deployed image is changed by local validation.

Next safe action: none within this completed workstream. Retain this plan and its evidence for traceability.
