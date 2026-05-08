# Fork notes

fiskaly's fork of [`invopop/gobl`](https://github.com/invopop/gobl).

## Branch layout

| Branch | State |
|---|---|
| `main` | Mirror of upstream `main`. No fiskaly changes. |
| `master` | Fiskaly default branch. Upstream + our patches. |
| `unified/META-3183_v306` | Patch applied on upstream tag `v0.306.0`. Tagged `v0.306.1`. **This is what consumers pin.** |
| `unified/META-3183_add_extra_org_registration_fields` | Same patch applied on upstream `main` HEAD. Kept as the source for the upstream PR. |

## Divergence

| Tag | Base | Patch |
|---|---|---|
| `v0.306.1` | upstream `v0.306.0` (`8696b946`) | `95001a84` — adds `LiquidationState` and `SoleShareholder` to `org.Registration` |

`org/registration.go`: two free-form string fields on `Registration`. `LiquidationState` (`LS` / `LN`) maps to FatturaPA `<StatoLiquidazione>`; `SoleShareholder` (`SU` / `SM`) maps to `<SocioUnico>`. Both normalize via `cbc.NormalizeString`. No enum validation — matches the existing free-form treatment of `Office`/`Entry`/etc.

## Why

FatturaPA's `IscrizioneREA` block requires both elements for capital companies. Without these fields, [`invopop/gobl.fatturapa`](https://github.com/invopop/gobl.fatturapa) cannot emit `<SocioUnico>` and is forced to hardcode `<StatoLiquidazione>` to `"LN"` — companies in liquidation get structurally incorrect XML; sole-shareholder SRLs lose their Civil Code Art. 2470 disclosure.

The upstream doc-comment on `org.Registration` invites country-specific extensions: *"based on the details required for spain. If your country requires additional fields, please let us know."*

## Forward-port

When upstream cuts a new tag (e.g. `v0.310.0`):

1. `git fetch upstream --tags`
2. `git checkout -b unified/META-3183_v310 v0.310.0`
3. `git cherry-pick 95001a84` (or re-apply by hand if conflicts).
4. `go test ./org/...`
5. Push branch + tag `v0.310.1`. Update consumers' `go.mod` replace.

If/when the upstream PR is accepted, drop the fork — bump consumers to the upstream release, delete the `v306` branch and tag.

## Upstream PR

TBD. Source: `unified/META-3183_add_extra_org_registration_fields` (commit `a6236bb2`, applied on upstream `main` HEAD).
