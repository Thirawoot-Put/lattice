# Changelog

## Unreleased patch candidate

- Fixed duplicate `config-reference` extraction when one `SetBaseURL` call is also a named struct field initializer.
- Improved observation collision diagnostics with both scopes and safe source references.
- Advanced the source analyzer to v9; ingestion rebuilds incompatible snapshots. Observation IDs change, while logical IDs and storage/mapping schemas remain stable. Review observation-ID mappings after upgrade.
- Verified an isolated 29-repository KTB ingestion and unchanged snapshot reuse; see `docs/verification/p0-observation-identity-2026-12-21.md` for limits.

## v1.0.1 local patch acceptance

Owner accepted the scoped P0 results on 2026-12-21 and authorized final local release after clean-artifact verification. The 29-repository measurements are an observed baseline, not a platform performance threshold. See `docs/verification/v1.0.1-patch-acceptance.md` and `docs/migration/v1.0.1-patch.md`.
