#!/usr/bin/env python3
"""Run Phase 01 black-box CLI checks against disposable local projects."""
from pathlib import Path
import json, os, subprocess, tempfile
from jsonschema import Draft202012Validator, FormatChecker

ROOT=Path(__file__).resolve().parents[1]
CONTRACT=ROOT/'contracts/v1'
def schema(name):return json.loads((CONTRACT/f'{name}.schema.json').read_text())
def validate(value,name):Draft202012Validator(schema(name),format_checker=FormatChecker()).validate(value)
def main():
    with tempfile.TemporaryDirectory(prefix='lattice-phase01-') as d:
        tmp=Path(d);binary=tmp/'lattice'
        subprocess.run(['go','build','-o',str(binary),'./cmd/lattice'],cwd=ROOT,check=True)
        config=tmp/'local'/'config.yaml'
        env={**os.environ,'LATTICE_CONFIG':str(config)}
        cases=0
        def call(args,code=None,data_schema=None):
            nonlocal cases
            result=subprocess.run([str(binary),'--json',*args],env=env,text=True,capture_output=True)
            try:out=json.loads(result.stdout)
            except json.JSONDecodeError as exc:raise AssertionError((args,result.stdout,result.stderr)) from exc
            validate(out,'response')
            if code is None:
                assert result.returncode==0,(args,result.returncode,out,result.stderr)
                assert out['ok'] is True
                if data_schema:validate(out['data'],data_schema)
            else:
                assert result.returncode!=0,(args,out)
                assert out['ok'] is False and out['error']['code']==code,(args,out)
            cases+=1
            return out
        call(['project','status'],'PROJECT_NOT_SELECTED')
        d0=call(['doctor'],data_schema='doctor')
        assert d0['data']['overall']=='blocked' and 'projectId' not in d0
        checkout=tmp/'checkout';checkout.mkdir()
        def git(*args):return subprocess.run(['git','-C',str(checkout),*args],check=True,capture_output=True,text=True).stdout.strip()
        git('init','-q');git('config','user.email','fixture@example.invalid');git('config','user.name','Fixture')
        source=checkout/'main.go';source.write_text('package fixture\n');git('add','main.go');git('commit','-qm','fixture');sha=git('rev-parse','HEAD')
        source.write_text('package changed\n')
        proj=tmp/'project';proj.mkdir();manifest=proj/'lattice.project.yaml'
        body='schemaVersion: 1\nprojectId: demo\nname: Demo\nrepositories:\n  - id: api\n    source: https://example.invalid/api.git\n    desiredRef: HEAD\n'
        manifest.write_text(body)
        call(['project','add',str(manifest)])
        call(['project','use','demo'])
        status=call(['project','status'],data_schema='project-status')
        assert status['data']['repositories'][0]['desiredRef']=='HEAD'
        call(['repository','set-path','api',str(checkout)])
        status=call(['project','status'],data_schema='project-status')
        assert status['data']['repositories'][0]['desiredRevision']==sha
        assert status['data']['repositories'][0]['activeRevision'] is None
        assert source.read_text()=='package changed\n'
        call(['storage','info'],'STORAGE_NOT_INITIALIZED')
        init=call(['storage','init'],data_schema='storage-info')
        assert init['data']['walMode'] and init['data']['schemaVersion']==1 and init['data']['knowledgeViewId'] is None
        call(['storage','info'],data_schema='storage-info')
        ready=call(['doctor'],data_schema='doctor')
        assert ready['data']['overall']=='partial' and ready.get('knowledgeViewId') is None
        bad=tmp/'duplicate.yaml';bad.write_text(body.replace('projectId: demo','projectId: demo\nprojectId: other'))
        call(['project','add',str(bad)],'INVALID_MANIFEST')
        other=tmp/'other';other.mkdir();other_manifest=other/'lattice.project.yaml';other_manifest.write_text(body.replace('projectId: demo','projectId: other'))
        override=call(['--project',str(other_manifest),'project','status'],data_schema='project-status')
        assert override['projectId']=='other'
        call(['--project',str(other_manifest),'storage','info'],'STORAGE_NOT_INITIALIZED')
        assert call(['project','status'],data_schema='project-status')['projectId']=='demo'
        print(f'PASS Phase 01 CLI acceptance: {cases} schema-validated invocations; project isolation, Git safety, WAL, diagnostics and failures')
if __name__=='__main__':main()
