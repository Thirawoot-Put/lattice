#!/usr/bin/env python3
"""Config-scoped HTTP binding, Gin route and revision lifecycle acceptance."""
import json, os, subprocess, tempfile
from pathlib import Path
from jsonschema import Draft202012Validator

ROOT=Path(__file__).resolve().parents[1]

def main():
    with tempfile.TemporaryDirectory(prefix="lattice-phase10-") as directory:
        lab=Path(directory);binary=lab/"lattice"
        subprocess.run(["go","build","-tags","sqlite_fts5","-o",str(binary),"./cmd/lattice"],cwd=ROOT,check=True)
        subprocess.run([str(ROOT/"scripts/init_phase02_fixture.sh"),str(lab)],cwd=ROOT,check=True,capture_output=True)
        caller=lab/"source/report-worker/client.go"
        caller.write_text(caller.read_text()+'''
func LoadExtra() error {
 client := resty.New()
 client.SetBaseURL(os.Getenv("ACCOUNT_API_URL"))
 _, err := client.R().Post("/api/v1/extra")
 return err
}
''')
        target=lab/"source/account-api"
        (target/"gin_root.go").write_text('''package accountapi
import "github.com/gin-gonic/gin"
func Setup(r *gin.Engine) { api:=r.Group("/api"); registerGin(api) }
''')
        (target/"gin_routes.go").write_text('''package accountapi
import "github.com/gin-gonic/gin"
func registerGin(r *gin.RouterGroup) { v:=r.Group("/v1"); v.POST("/extra", listAccounts); v.POST("/later", listAccounts) }
''')
        for repo in (lab/"source/report-worker",target):
            subprocess.run(["git","-C",str(repo),"add","."],check=True)
            subprocess.run(["git","-C",str(repo),"commit","-qm","Phase 10 fixture"],check=True)
        manifest=lab/"project/lattice.project.yaml";manifest.write_text(manifest.read_text().replace("name: Synthetic Platform\n","name: Synthetic Platform\nenvironment: sit2\n").replace("mappings:\n  - mappings/http.yaml","mappings:\n  - mappings/http-v3.yaml"))
        mapping=lab/"project/mappings/http-v3.yaml"
        mapping.write_text('''schemaVersion: 3
id: bind-account-api
projectId: synthetic-platform
environment: sit2
sourceRepositoryId: report-worker
sourceServiceId: report-worker
configReference: ACCOUNT_API_URL
targetId: account-service
status: proposed
evidence:
  - synthetic:config-review
''')
        env={**os.environ,"LATTICE_CONFIG":str(lab/"config.yaml")};calls=0
        response_schema=json.loads((ROOT/"contracts/v1/response.schema.json").read_text())
        def call(*args,error=None):
            nonlocal calls
            p=subprocess.run([str(binary),"--json",*map(str,args)],env=env,text=True,capture_output=True);calls+=1
            data=json.loads(p.stdout)
            Draft202012Validator(response_schema).validate(data)
            assert (p.returncode==0)==(error is None),(args,p.returncode,data,p.stderr)
            if error: assert data["error"]["code"]==error,(args,data)
            return data
        call("project","add",manifest);call("project","use","synthetic-platform")
        for repo in ("account-api","report-worker"):call("repository","set-path",repo,lab/"source"/repo)
        first=call("ingest","run")["data"]
        assert sorted(first["analyzedRepositories"])==["account-api","report-worker"]
        route_items=call("query","search","/api/v1/extra")["data"]["items"]
        routes=[x for x in route_items if x["entityType"]=="http-route" and x["attributes"].get("path")=="/api/v1/extra"]
        assert len(routes)==1 and routes[0]["attributes"]["handler"]=="listAccounts",routes
        requests=call("evidence","list")["data"]["requests"]
        binding_requests=[x for x in requests if x["kind"]=="mapping" and len(x.get("subjectIds",[]))==2]
        assert len(binding_requests)==1,binding_requests
        Draft202012Validator(json.loads((ROOT/"contracts/v1/evidence-request.schema.json").read_text())).validate(binding_requests[0])
        mapping_schema=Draft202012Validator(json.loads((ROOT/"contracts/v3/mapping.schema.json").read_text()))
        validated=call("mapping","validate",mapping)["data"]
        mapping_schema.validate(validated)
        invalid=dict(validated);invalid.pop("configReference")
        assert not mapping_schema.is_valid(invalid)
        preview=call("mapping","preview",mapping)["data"]
        assert preview["affectedCount"]==2 and preview["wouldChange"] and all(x["projected"]["serviceStatus"]=="resolved" for x in preview["affected"]),preview
        assert all(x["projected"]["status"]=="resolved" for x in preview["affected"]),preview
        mapping.write_text(mapping.read_text().replace("status: proposed","status: accepted"))
        accepted=call("evidence","submit",mapping)["data"]
        assert accepted["analyzedRepositories"]==[] and sorted(accepted["reusedRepositories"])==["account-api","report-worker"]
        for item in preview["affected"]:
            oid=item["observationId"]
            result=call("query","get",oid)["data"]["resolution"]
            Draft202012Validator(json.loads((ROOT/"contracts/v1/resolution.schema.json").read_text())).validate(result)
            assert result["status"]=="resolved" and result["serviceTargetId"]=="account-service",result
            edge=call("query","forward",oid)["data"]["edges"][0]
            assert edge["targetId"]==result["targetId"]
            reverse=call("query","reverse",edge["targetId"])["data"]["edges"]
            assert any(x["observationIds"]==[oid] for x in reverse)
        caller.write_text(caller.read_text()+'''
func LoadLater() error {
 client:=resty.New(); client.SetBaseURL(os.Getenv("ACCOUNT_API_URL"))
 _,err:=client.R().Post("/api/v1/later");return err
}
func LoadMissing() error {
 client:=resty.New(); client.SetBaseURL(os.Getenv("ACCOUNT_API_URL"))
 _,err:=client.R().Put("/api/v1/missing");return err
}
''')
        subprocess.run(["git","-C",str(caller.parent),"add","client.go"],check=True)
        subprocess.run(["git","-C",str(caller.parent),"commit","-qm","additional operations"],check=True)
        changed=call("ingest","run")["data"]
        assert changed["analyzedRepositories"]==["report-worker"] and changed["reusedRepositories"]==["account-api"]
        later=call("query","search","/api/v1/later")["data"]["items"]
        outbound=[o for o in later if o["entityType"]=="http-outbound" and o["attributes"].get("path")=="/api/v1/later"]
        assert len(outbound)==1
        later_result=call("query","get",outbound[0]["id"])["data"]["resolution"]
        assert later_result["serviceStatus"]=="resolved" and later_result["status"]=="resolved"
        missing=call("query","search","/api/v1/missing")["data"]["items"]
        miss=[o for o in missing if o["entityType"]=="http-outbound" and o["attributes"].get("path")=="/api/v1/missing"]
        assert len(miss)==1
        missing_result=call("query","get",miss[0]["id"])["data"]["resolution"]
        assert missing_result["serviceStatus"]=="resolved" and missing_result["status"]=="unresolved"
        assert any(x["kind"]=="source" and x["subjectId"]==miss[0]["id"] for x in call("evidence","list")["data"]["requests"])
        duplicate=lab/"project/mappings/duplicate.yaml";duplicate.write_text(mapping.read_text().replace("bind-account-api","bind-account-api-duplicate"))
        manifest.write_text(manifest.read_text().replace("  - mappings/http-v3.yaml\n","  - mappings/http-v3.yaml\n  - mappings/duplicate.yaml\n"))
        active=call("storage","info")["knowledgeViewId"]
        call("evidence","submit-batch",error="INVALID_MAPPING")
        assert call("storage","info")["knowledgeViewId"]==active
        duplicate.write_text(mapping.read_text())
        duplicate_id=call("mapping","validate",mapping,error="INVALID_MAPPING")
        assert "duplicate mapping ID" in duplicate_id["error"]["message"],duplicate_id
        assert call("storage","info")["knowledgeViewId"]==active
        duplicate.write_text(mapping.read_text().replace("bind-account-api", "bind-account-api-other").replace("targetId: account-service", "targetId: other-service").replace("status: accepted", "status: proposed"))
        conflict=call("mapping","validate",mapping,error="INVALID_MAPPING")
        assert "conflicting targets" in conflict["error"]["message"],conflict
        manifest.write_text(manifest.read_text().replace("  - mappings/duplicate.yaml\n", "").replace("environment: sit2","environment: uat"))
        other=call("ingest","run")["data"]
        assert other["analyzedRepositories"]==[] and len(other["reusedRepositories"])==2
        now=call("query","get",outbound[0]["id"])["data"]["resolution"]
        assert now["serviceStatus"]=="unresolved",now
        print(f"PASS Phase 10 acceptance: {calls} contract-validated CLI calls; Gin, shared binding, revision, conflict, environment and endpoint stages")
if __name__=="__main__": main()
