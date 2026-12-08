# Synthetic platform project

`source/account-api` and `source/report-worker` are invented Go source fixtures. The latter uses a Resty-shaped call and Kafka consumer; the former has a Chi route, SQL/Redis/Kafka references and a gateway route file. Run `scripts/init_phase02_fixture.sh <empty-lab-directory>` from the Lattice repository to copy them into two disposable Git repositories and create a project manifest plus proposed mapping. `docs/testing/gate-c-human.md` gives tested commands for Go/integration knowledge, branch changes, incremental reuse and recovery. No real service or network connection is needed; the source fixtures are parsed from Git and are not built as part of the Lattice module.

The checked-in `lattice.project.yaml` and `mappings/http.yaml` remain versioned contract examples. The fixture script generates the runnable project with local `HEAD` refs.
