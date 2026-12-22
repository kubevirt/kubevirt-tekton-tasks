# Build & Dependencies

## Build system

- Root build: `makefile` (lowercase), not `Makefile`.
- **All Go builds use vendored deps**: `GOFLAGS=-mod=vendor`.
- After any dependency change: **ALWAYS** run `make vendor` (runs `go mod tidy` + `go mod vendor`).
- Go version: defined in `go.mod` (check the `go` directive). Pinned Kubernetes/OpenShift/CDI versions via `replace` directives in `go.mod`.
- **Do NOT bump the Go version without confirmation.** Before upgrading, verify which Go version the midstream is using - the upstream version must stay compatible. On **release branches**, never bump the Go version as it would break midstream builds.

## Python and Ansible requirements

Use a maintained Python 3 release. The Go version check runs `python3 scripts/check-go-version-bump.py` on GitHub's `ubuntu-latest` runner, so its interpreter can change with the runner image. The script uses `str.removeprefix()`, introduced in Python 3.9. The project has no Python version test matrix. See the [Python release status](https://devguide.python.org/versions/).

Run the executable Windows EFI installer helper as `./getisourl.py` from its directory. Its shebang selects `python3` on your path. Install Selenium for that interpreter and provide Chromium and a compatible ChromeDriver as described in the [installer instructions](../release/pipelines/windows-efi-installer/README.md#obtaining-a-download-url-in-an-automated-way).

For `make generate-yaml-tasks` and `make generate-pipelines`, choose a maintained ansible-core release that supports your controller Python. Python 3.14 with ansible-core 2.22 is one tested combination. Run `ansible-playbook --version` to see both versions. See the [ansible-core support matrix](https://docs.ansible.com/projects/ansible/latest/reference_appendices/release_and_maintenance.html#ansible-core-support-matrix).

The pipeline playbook relies on the environment lookup's `default` option, introduced in ansible-core 2.13. With 2.11.12 and 2.12.10, leaving `USE_RESOLVER_IN_MANIFESTS` and `DOWNLOAD_CONFIGMAPS` unset produces a successful run that omits hub resolver references and ConfigMap import tasks from both Windows pipelines. See the [environment lookup documentation](https://docs.ansible.com/projects/ansible/latest/collections/ansible/builtin/env_lookup.html).

### Contributor hosts

The existing build and generation workflows use **Linux with Bash**. Native Windows and macOS execution of these workflows, including Python helpers such as `getisourl.py`, is not validated by repository CI. Use a Linux environment to follow the documented workflow. This host expectation is separate from the OKD/OCP target clusters below and from Windows guests managed by the tasks.

## Build commands

```bash
# Generate task YAML from Ansible templates (only when templates change)
make generate-yaml-tasks

# Generate pipeline YAML
make generate-pipelines

# Build and push images to cluster registry, deploy tasks
make cluster-sync

# Sync a single task
./scripts/cluster-sync.sh execute-in-vm

# Build multi-arch release images (podman, linux/amd64+arm64+s390x)
make build-release-images

# Full release: generate YAML + build + push images
make release
```

## Container images

- Built with **Podman** (not Docker). Multi-arch: `linux/amd64`, `linux/arm64`, `linux/s390x`.
- `build/Containerfile`: CentOS Stream builder + runtime with xorriso, ssh, nbdkit, qemu-img. Check the file for current Go and base image versions.
- `build/Containerfile.DiskVirt`: Builds disk-virt tasks on a libguestfs-tools base. Check the file for the current base image tag.
- Images pushed to `quay.io/kubevirt/tekton-tasks` and `quay.io/kubevirt/tekton-tasks-disk-virt`.

## Supported environments

- **OKD** (OpenShift Kubernetes Distribution)
- **OCP** (OpenShift Container Platform)

## Troubleshooting

- Build fails with module errors: run `make vendor` first.
- Cluster sync issues: verify cluster registry is accessible and permissions are set.

---
<- Back to [AGENTS.md](../AGENTS.md) | [Documentation Index](../AGENTS.md#documentation)
