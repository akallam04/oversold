# Expectation format v1

An expectations file lists scenarios and says, for every check each one runs, whether that check should pass in every run, fail in every run, or fail in at least one run. `oversold expect` runs the cases that cover one Medusa version through the normal runner on that version and compares the counts with the file. `make repro` runs [expectations/medusa.yaml](../expectations/medusa.yaml) this way.

```sh
./bin/oversold expect expectations/medusa.yaml
./bin/oversold expect expectations/medusa.yaml --version 2.21.2
./bin/oversold expect expectations/medusa.yaml --runs 10
./bin/oversold versions
```

## Decoding rules

- The file holds exactly one YAML document.
- Decoding is strict. A field that is not listed below is an error, at any level, and so is a check name given twice in one case.
- Every scenario a case names is loaded and validated with the same rules as `oversold validate`. A scenario that does not validate makes the file invalid.
- `oversold expect` prints every problem it finds, one per line, and exits 2 without touching Docker.

## Fields

| Field | Type | Required | Rules |
|---|---|---|---|
| `schema` | string | yes | Must be `oversold.expect/v1`. |
| `description` | string | no | Plain text. |
| `runs` | integer | yes | Runs per case, from 1 to 1000. It replaces each scenario's own `runs`. `oversold expect --runs N` overrides it. |
| `cases` | list | yes | At least one case. |
| `cases[].scenario` | string | yes | A scenario file, as a clean path relative to the repository root, for example `scenarios/medusa/normal-checkout.yaml`. No absolute paths and no `..`. Two cases can name the same scenario only when their `from` and `until` ranges do not overlap. |
| `cases[].note` | string | no | One line of at most 80 characters, for example the issue the case targets. Shown in the summary. |
| `cases[].from` | string | no | The first Medusa version the case covers, for example `2.25.1`. Three numbers, with no `v` and no pre-release tag. |
| `cases[].until` | string | no | The last Medusa version the case covers, for example `2.25.0`. Same form as `from`, and not before it. |
| `cases[].expect` | map | yes | Check name to expectation. It must name every check the scenario runs (every check when the scenario leaves `checks` out), and no other check. |

Expectations:

| Value | Met when |
|---|---|
| `pass_every_run` | The check passed in every planned run. |
| `fail_every_run` | The check failed in every planned run. |
| `fail_at_least_once` | The check failed in at least one run. |

Use `fail_at_least_once` for races that do not lose every time, such as two servers completing at the same moment.

## Medusa version bounds

`from` and `until` both include the version they name. Versions compare number by number, so 2.25.10 comes after 2.25.9. A case with neither covers every version.

The schema stays `oversold.expect/v1`. A file without `from` and `until` means what it meant before they existed, and Oversold builds from before them reject a file that uses them, since decoding is strict.

Use them when a Medusa release stops a known bug. End the bug case with `until` at the last release that still has the bug, and add a case for the same scenario with `from` at the release that stopped it. [expectations/medusa.yaml](../expectations/medusa.yaml) does this for #16502: the bug case covers releases until 2.25.0, and from 2.25.1 the same scenario must pass every check.

## What `oversold expect` does

1. Validate the file. Pick the Medusa version: `--version X`, or the newest folder under `targets/medusa/versions/` when it is left out. Every case that covers that version runs on it, whatever `target.version` its scenario names. The other cases are not run, and one line for each says so. If no case covers the version, exit 2 without touching Docker.
2. Create `runs/<UTC time>-expect-<version>/`.
3. Make sure the Medusa image and the template database for that version exist, building them if needed, and time each step.
4. Run each case as `oversold run` would, with the same resets, histories, checks and reports, writing its run folder inside the expect folder.
5. Write `summary.json` and `summary.md` in the expect folder, print the table and one line for each expectation that was not met, and print the summary paths last.

`oversold versions` prints the Medusa versions Oversold can run, oldest first, one per line. It runs the same folder checks as `oversold run` and exits 2 if a version folder is invalid.

## Summary

`summary.md` and `summary.json` hold one row per case and check: the fail count out of the planned runs, the expectation, and whether it was met. They also hold the Medusa version, the image ID, the Oversold commit and whether its tree had uncommitted changes, how long the image and the template database took to build (or that they were already present), and the total time. Cases that cover other Medusa versions are listed with their range under "Not run on Medusa X". Errors are masked like histories before they are written.

An expectation that was not met gets one line, for example:

```
single-cart-over-demand on 2.23.0: no_oversell failed in 0 of 3 runs, expected every run. Medusa may have changed this; run the full scenario set before saying so.
```

A few runs on one machine cannot show that a bug is fixed. Run every scenario with its full run count before saying so.

## Exit codes

| Code | Meaning |
|---|---|
| 0 | Every expectation was met. |
| 1 | At least one expectation was not met. |
| 2 | Invalid file, bad usage, or no case covers the Medusa version. |
| 3 | At least one run was inconclusive, a run set stopped early, or the harness failed. This wins over 1, since the counts cannot be trusted then. |

## Example

```yaml
schema: oversold.expect/v1
description: One known bug next to its control.
runs: 3
cases:
  - scenario: scenarios/medusa/single-cart-over-demand.yaml
    note: "#16502"
    expect:
      no_oversell: fail_every_run
      reserved_matches_reservations: pass_every_run
      one_order_per_cart: pass_every_run
      no_orphaned_orders: pass_every_run
      no_missing_orders: pass_every_run
  - scenario: scenarios/medusa/normal-checkout.yaml
    note: "control for #16502"
    expect:
      no_oversell: pass_every_run
      reserved_matches_reservations: pass_every_run
      one_order_per_cart: pass_every_run
      no_orphaned_orders: pass_every_run
      no_missing_orders: pass_every_run
```
