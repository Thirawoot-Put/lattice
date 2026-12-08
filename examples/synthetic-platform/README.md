# Synthetic platform project

`source/account-api` and `source/report-worker` are invented Go source fixtures. The latter uses a Resty-shaped call and the former a Chi route. Run `scripts/init_phase02_fixture.sh <empty-lab-directory>` from the Lattice repository to copy them into two disposable Git repositories and create a project manifest plus proposed mapping. `docs/testing/phase02-human.md` gives verified commands for ingestion, human binding and queries. No real service or network connection is needed; the source fixtures are parsed from Git and are not built as part of the Lattice module.

The checked-in `lattice.project.yaml` and `mappings/http.yaml` remain versioned contract examples. The fixture script generates the runnable project with local `HEAD` refs.
