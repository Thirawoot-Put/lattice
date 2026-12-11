#!/usr/bin/env python3
"""Three-repository HTTP graph and bounded reverse/impact acceptance."""
import json,os,subprocess,tempfile
from pathlib import Path
from jsonschema import Draft202012Validator
ROOT=Path(__file__).resolve().parents[1]

def main():
    with tempfile.TemporaryDirectory(prefix="lattice-phase10-graph-") as directory:
        lab=Path(directory);binary=lab/"lattice";project=lab/"project";project.mkdir();(project/"mappings").mkdir();(lab/"source").mkdir()
        subprocess.run(["go","build","-tags","sqlite_fts5","-o",str(binary),"./cmd/lattice"],cwd=ROOT,check=True)
        sources={
          "front":{"main.go":'''package front
import "os"
func Send(client interface{}) { client.SetBaseURL(os.Getenv("MID_URL")); client.R().Get("/mid") }
'''},
          "mid":{"routes_a.go":'''package mid
import "github.com/gin-gonic/gin"
func Setup(r *gin.Engine) { group:=r.Group("/"); register(group) }
''',"routes_b.go":'''package mid
import "github.com/gin-gonic/gin"
func register(r *gin.RouterGroup) { r.GET("/mid", handle) }
''',"client.go":'''package mid
import "os"
func handle() { client:=NewClient(); client.SetBaseURL(os.Getenv("DOWN_URL")); client.R().Get("/down") }
'''},
          "down":{"routes.go":'''package down
func Routes(router interface{}) { router.Get("/down", serve) }
func serve() {}
'''}
        }
        for repo,files in sources.items():
            folder=lab/"source"/repo;folder.mkdir()
            for name,body in files.items():(folder/name).write_text(body)
            subprocess.run(["git","-C",str(folder),"init","-q"],check=True)
            subprocess.run(["git","-C",str(folder),"config","user.email","fixture@example.invalid"],check=True)
            subprocess.run(["git","-C",str(folder),"config","user.name","Fixture"],check=True)
            subprocess.run(["git","-C",str(folder),"add","."],check=True)
            subprocess.run(["git","-C",str(folder),"commit","-qm","fixture"],check=True)
        (project/"lattice.project.yaml").write_text('''schemaVersion: 1
projectId: graph-demo
name: HTTP graph fixture
environment: demo
repositories:
  - {id: front, source: local:front, desiredRef: HEAD, language: go, services: [front]}
  - {id: mid, source: local:mid, desiredRef: HEAD, language: go, services: [mid]}
  - {id: down, source: local:down, desiredRef: HEAD, language: go, services: [down]}
mappings:
  - mappings/front.yaml
  - mappings/mid.yaml
''')
        for filename,repo,service,ref,target in (("front.yaml","front","front","MID_URL","mid"),("mid.yaml","mid","mid","DOWN_URL","down")):
            (project/"mappings"/filename).write_text(f'''schemaVersion: 3
id: bind-{repo}
projectId: graph-demo
environment: demo
sourceRepositoryId: {repo}
sourceServiceId: {service}
configReference: {ref}
targetId: {target}
status: accepted
evidence:
  - synthetic:reviewed-binding
''')
        env={**os.environ,"LATTICE_CONFIG":str(lab/"config.yaml")};calls=0
        schema=json.loads((ROOT/"contracts/v1/response.schema.json").read_text())
        def call(*args):
            nonlocal calls
            p=subprocess.run([str(binary),"--json",*map(str,args)],env=env,text=True,capture_output=True);calls+=1
            body=json.loads(p.stdout);Draft202012Validator(schema).validate(body)
            assert p.returncode==0,(args,body,p.stderr)
            return body
        call("project","add",project/"lattice.project.yaml");call("project","use","graph-demo")
        for repo in sources:call("repository","set-path",repo,lab/"source"/repo)
        initial=call("ingest","run")["data"]
        assert sorted(initial["analyzedRepositories"])==["down","front","mid"]
        def find(entity,path):
            return next(x for x in call("query","search",path)["data"]["items"] if x["entityType"]==entity and x["attributes"].get("path")==path)
        start=find("http-outbound","/mid");finish=find("http-route","/down")
        forward=call("query","forward",start["id"],"--max-depth","3")["data"]
        assert len(forward["edges"])==3 and forward["edges"][-1]["targetId"]==finish["id"],forward
        reverse=call("query","reverse",finish["id"],"--max-depth","3")["data"]
        assert len(reverse["edges"])==3 and reverse["nodes"][-1]["id"]==start["id"],reverse
        impact=call("query","impact",finish["id"],"--max-depth","3")["data"]
        Draft202012Validator(json.loads((ROOT/"contracts/v2/impact-result.schema.json").read_text())).validate(impact)
        assert impact["structural"],impact
        bounded=call("query","forward",start["id"],"--max-depth","1")
        assert len(bounded["data"]["edges"])==1 and bounded["truncated"]
        mid=lab/"source/mid/client.go";mid.write_text(mid.read_text().replace('client.R().Get("/down")','client.R().Get("/down"); client.R().Post("/other")'))
        subprocess.run(["git","-C",str(mid.parent),"add","client.go"],check=True)
        subprocess.run(["git","-C",str(mid.parent),"commit","-qm","second outbound"],check=True)
        changed=call("ingest","run")["data"]
        assert changed["analyzedRepositories"]==["mid"] and sorted(changed["reusedRepositories"])==["down","front"]
        partial=call("query","forward",start["id"],"--max-depth","3")
        assert len(partial["data"]["edges"])==1 and any("fan-out" in u for u in partial["unknowns"]),partial
        print(f"PASS Phase 10 multi-hop acceptance: {calls} contract-validated CLI calls; three-repository traversal, reverse, impact, bounds and fan-out limit")
if __name__=="__main__":main()
