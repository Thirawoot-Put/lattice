# Proposed project instruction correction — not applied

The permanent `dlp` project's `docs/agent-tasks.md` intentionally preserves pre-acceptance benchmark prompts and blank scoring anchors, but its Task A/B text says the active binding is proposed or absent. An external agent encountered that stale wording after Gate E. The project root is owner-accepted and was not edited during this review.

After owner authorization to edit the permanent project, add this short operational note immediately below that file's title, leaving the historical prompts and measurements intact:

> **Current operations:** The tasks below are historical pre-acceptance prompts. Before using them for a new investigation, run `lattice --json version`, `lattice --json project inspect` and `lattice --json knowledge status` against the selected `LATTICE_CONFIG`. Use the returned project, environment, source revisions, active view ID and freshness. Obtain current mapping status through `lattice --json mapping validate <mapping-path>` and `lattice --json mapping preview <mapping-path>` using a path listed by `project inspect`. Treat the accepted/resolved status as a current CLI result, not as a statement inherited from the prompts. If freshness is stale or a mapping is only proposed, report that state and do not promote candidate links to accepted facts. Never infer a runtime call from source or mapping evidence.

The package README and Gate E record may retain their pinned historical view and acceptance outcome; operational agent instructions should derive mutable status from the CLI. No source, mapping, manifest or state change is needed for this correction.

Verified in an isolated copy at `/private/tmp/lattice-gatef-instruction-check`: after inserting this operational note, the tested CLI registered `dlp`, ingested the three pinned repositories into a new view, and `project inspect`, `knowledge status`, `mapping validate` and `mapping preview` reported `sit2`, current mapping, `accepted` and 8/8 resolved operations with `wouldChange: false`. The permanent project file was not edited.
