# RouterOS compatibility

The initial compatibility targets are RouterOS **7.25.2 stable** and **7.24.7
long-term**, pinned in `.github/chr-versions.json`. These are targets under
validation, not a claim that the inherited acceptance suite currently passes.
No new provider resources or data sources are introduced by this work.

Each provider release will document the exact stable and long-term versions
validated for that release. Other versions may work but are outside the supported
matrix. A channel update must pass before support is declared.

## Local tests

`make test` builds and runs tests without a device. Acceptance tests skip unless
`TF_ACC=1` is set. Never run the acceptance suite against a production router:
it creates, changes and deletes network configuration.

## Disposable CHR acceptance environment

On an x86 Linux host with QEMU, KVM, Go, Terraform, curl and unzip installed:

```sh
export CHR_WORKDIR="$(mktemp -d)"
export ROS_VERSION=7.25.2 ROS_USERNAME=admin ROS_PASSWORD='RouterTest1!'
export ROS_HOSTURL=https://127.0.0.1:18443 ROS_INSECURE=true
export ROS_API_PORT=18729 ROS_API_PLAIN_PORT=18728 ROS_REST_PORT=18443
trap 'bash scripts/chr.sh stop' EXIT
bash scripts/chr.sh start "$ROS_VERSION"
go run ./tools/testenv
make test-acceptance
```

Repeat on a fresh VM for the long-term version. A raw official MikroTik CHR image
is cached, but QEMU writes only to a disposable snapshot. All forwarded ports bind
to loopback. Four interfaces (`ether1` through `ether4`) are available to tests;
`ether5` carries management traffic so an interface test cannot disable the API
connection merely by changing `ether1`.

Tests run serially because the inherited suite shares device settings, provider
instances and transport environment variables. Both classic API and REST are
exercised. GitHub Actions retains JSON test results and the serial console, even
when tests fail. Terraform is used by the inherited acceptance framework; this
does not yet constitute separate OpenTofu CLI acceptance coverage.

## Coverage and outstanding work

CHR cannot validate physical radios, switch chips, or missing optional packages.
Hardware-dependent tests and skips must be documented individually; a green CHR
run alone does not establish complete hardware compatibility. Existing tests also
leave some resources and attribute combinations untested.

Before the first maintained release:

- Triage acceptance failures on both versions and add regression tests for fixes.
- Audit schema drift beyond the attributes exercised by existing tests.
- Verify upgrades from v1.99.1 state and empty plans after apply.
- Validate hardware-specific behavior separately.
- Configure signed fork releases and provider-address migration instructions.
- Automate version-update PRs using the same GitHub App pattern as external-dns.

`go run ./tools/fetch-chr-versions` discovers the current stable and long-term
versions from MikroTik feeds. Discovery fails if either feed cannot be read and
retains both channel entries if they happen to use the same version. Its richer
JSON output includes download URLs; review changes before updating the pinned
matrix. The scheduled acceptance job currently revalidates the pinned matrix.
