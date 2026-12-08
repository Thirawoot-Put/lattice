#!/usr/bin/env python3
"""Black-box Phase 02 acceptance over disposable pinned Git repositories."""
from pathlib import Path
import json, os, subprocess, tempfile
from jsonschema import Draft202012Validator, FormatChecker

ROOT=Path(__file__).resolve().parents[1]
def validate(obj,name):
    schema=json.loads((ROOT/'contracts/v1'/f'{name}.schema.json').read_text())
    Draft202012Validator(schema,format_checker=FormatChecker()).validate(obj)
def main():
  with tempfile.TemporaryDirectory(prefix='lattice-phase02-') as d:
    lab=Path(d);binary=lab/'lattice';subprocess.run(['go','build','-o',str(binary),'./cmd/lattice'],cwd=ROOT,check=True)
    subprocess.run([str(ROOT/'scripts/init_phase02_fixture.sh'),str(lab)],cwd=ROOT,check=True,capture_output=True)
    env={**os.environ,'LATTICE_CONFIG':str(lab/'config.yaml')};calls=0
    def call(*args,error=None):
      nonlocal calls
      p=subprocess.run([str(binary),'--json',*map(str,args)],env=env,text=True,capture_output=True);calls+=1
      try:o=json.loads(p.stdout)
      except Exception as e:raise AssertionError((args,p.returncode,p.stdout,p.stderr)) from e
      validate(o,'response')
      assert (p.returncode==0)==(error is None),(args,p.returncode,o)
      if error:assert o['error']['code']==error,(args,o)
      return o
    def git(repo,*args):return subprocess.run(['git','-C',str(lab/'source'/repo),*args],check=True,text=True,capture_output=True).stdout.strip()
    manifest=lab/'project/lattice.project.yaml';mapping=lab/'project/mappings/http.yaml'
    call('project','add',manifest);call('project','use','synthetic-platform')
    for repo in ('account-api','report-worker'):call('repository','set-path',repo,lab/'source'/repo)
    first=call('ingest','run');validate(first['data'],'ingest-result');assert first['data']['observationCount']>=3 and first['data']['resolutionCount']>=1
    assert sorted(first['data']['analyzedRepositories'])==['account-api','report-worker']
    first_view=first['knowledgeViewId'];revs={x['repositoryId']:x['sourceRevision'] for x in first['data']['repositorySnapshots']}
    requests=call('evidence','list')['data']['requests'];assert len(requests)==1 and requests[0]['id'].startswith('EVR-');validate(requests[0],'evidence-request')
    outbound=requests[0]['subjectId'];route=requests[0]['candidateIds'][0]
    before=call('query','forward',outbound);assert before['data']['edges']==[] and before['unknowns']
    src=call('source','show',outbound);validate(src['data']['observation'],'observation');assert 'client.R().Get("/accounts")' in src['data']['sourceLine']
    worker=lab/'source/report-worker/client.go';worker.write_text(worker.read_text().replace('Get("/accounts")','Post("/accounts")'))
    assert 'Get("/accounts")' in call('source','show',outbound)['data']['sourceLine']
    unchanged=call('ingest','run');assert unchanged['data']['analyzedRepositories']==[] and sorted(unchanged['data']['reusedRepositories'])==['account-api','report-worker']
    assert git('report-worker','status','--short').startswith('M ')
    # Invalid accepted mappings fail without switching the active view.
    mapping.write_text(mapping.read_text().replace('obs-pending',outbound).replace('status: proposed','status: accepted').replace('targetId: account-service','targetId: missing-service'))
    call('mapping','validate',mapping,error='INVALID_MAPPING');call('evidence','submit',mapping,error='INVALID_MAPPING')
    current=call('storage','info');assert current['knowledgeViewId']==unchanged['knowledgeViewId']
    mapping.write_text(mapping.read_text().replace('targetId: missing-service','targetId: account-service'))
    mapping.write_text(mapping.read_text()+'status: accepted\n')
    call('evidence','submit',mapping,error='INVALID_MAPPING')
    mapping.write_text(mapping.read_text().removesuffix('status: accepted\n'))
    valid=call('mapping','validate',mapping);validate(valid['data'],'mapping')
    resolved=call('evidence','submit',mapping);validate(resolved['data'],'ingest-result');assert resolved['data']['analyzedRepositories']==[] and len(resolved['data']['reusedRepositories'])==2
    assert {x['repositoryId']:x['sourceRevision'] for x in resolved['data']['repositorySnapshots']}==revs
    assert call('evidence','list')['data']['requests']==[]
    fwd=call('query','forward',outbound);rev=call('query','reverse',route)
    validate(fwd['data'],'query-result');validate(rev['data'],'query-result');assert len(fwd['data']['edges'])==1 and len(rev['data']['edges'])>=1
    assert fwd['data']['edges'][0]['targetId']==route and any(edge['observationIds']==[outbound] for edge in rev['data']['edges'])
    validate(fwd['data']['edges'][0],'resolution')
    bounded=call('query','forward',outbound,'--max-depth','0');assert bounded['truncated'] and bounded['data']['edges']==[]
    bounded=call('query','forward',outbound,'--max-nodes','1');assert bounded['truncated'] and bounded['data']['edges']==[]
    assert call('query','forward',outbound,'--limit','0',error='INVALID_ARGUMENT')
    assert len(call('query','search','/accounts')['data']['items'])>=2
    # A syntactically invalid new pinned revision preserves the active view.
    worker.write_text('package reportworker\nfunc broken( {\n');git('report-worker','add','client.go');git('report-worker','commit','-qm','broken source')
    call('ingest','run',error='ANALYSIS_FAILED');assert call('storage','info')['knowledgeViewId']==resolved['knowledgeViewId']
    assert 'Get("/accounts")' in call('source','show',outbound)['data']['sourceLine']
    status=call('project','status');r={x['repositoryId']:x for x in status['data']['repositories']};assert r['report-worker']['activeRevision']==revs['report-worker'] and r['report-worker']['freshness']=='stale'
    # Recovery from the bad commit; an accepted service mapping cannot invent a POST endpoint.
    fixture=(ROOT/'examples/synthetic-platform/source/report-worker/client.go').read_text().replace('Get("/accounts")','Post("/accounts")')
    worker.write_text(fixture);git('report-worker','add','client.go');git('report-worker','commit','-qm','valid POST source')
    mapping.write_text(mapping.read_text().replace('status: accepted','status: proposed'))
    changed=call('ingest','run');assert changed['data']['analyzedRepositories']==['report-worker'] and changed['data']['reusedRepositories']==['account-api']
    pending=call('evidence','list')['data']['requests'];assert len(pending)==1 and pending[0]['candidateIds']==[]
    new_outbound=pending[0]['subjectId'];assert new_outbound!=outbound
    mapping.write_text(mapping.read_text().replace(outbound,new_outbound).replace('status: proposed','status: accepted'))
    no_endpoint=call('evidence','submit',mapping);assert no_endpoint['data']['analyzedRepositories']==[]
    q=call('query','forward',new_outbound);assert q['data']['edges']==[] and 'no matching endpoint' in q['unknowns'][0]
    assert call('evidence','list')['data']['requests'][0]['subjectId']==new_outbound
    print(f'PASS Phase 02 acceptance: {calls} contract-validated CLI invocations; pinned source, missing/invalid mapping, resolution, forward/reverse bounds, reuse, rollback and unresolved endpoint')
if __name__=='__main__':main()
