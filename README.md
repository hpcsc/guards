# guards

`guards` runs deterministic architecture and convention checks over the changed surface of a branch. Declare your repository's layers and naming rules as data in `.guards.yml`; `guards` gates the commit when one breaks.

## Install

```sh
curl -fsSL https://raw.githubusercontent.com/hpcsc/guards/main/scripts/install.sh | sh
```

The installer downloads the latest release into `~/.local/bin`. Add `~/.local/bin` to your `PATH` if it isn't already.

To keep `guards` current, run `guards update`.

## Quick Start

1. In your repository root, write a `.guards.yml`:

```yaml
layers:
  order: [domain, application, infrastructure]
  map:
    domain:         ["internal/domain/"]
    application:    ["internal/app/"]
    infrastructure: ["internal/postgres/", "internal/kafka/"]
```

2. Run `guards` against your branch:

```sh
guards --base origin/main             # diff the working tree against main
guards origin/main..HEAD              # diff two specific refs
guards --all                          # check the whole tree
```

Guards reports every new upward import across the layer boundary defined in `.guards.yml`. A finding that existed before your branch produces no output — only changes you introduce are reported.

Pass `--json` for machine-readable output or `--exit-code` to exit non-zero when there are findings.