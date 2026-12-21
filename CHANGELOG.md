# Changelog

## Unreleased patch candidate

- Fixed duplicate `config-reference` extraction when one `SetBaseURL` call is also a named struct field initializer.
- Improved observation collision diagnostics with both scopes and safe source references.
- Advanced the source analyzer to v9; ingestion rebuilds incompatible snapshots. Observation IDs change, while logical IDs and storage/mapping schemas remain stable. Review observation-ID mappings after upgrade.
- Verified an isolated 29-repository KTB ingestion and unchanged snapshot reuse; see `docs/verification/p0-observation-identity-2026-12-21.md` for limits.
