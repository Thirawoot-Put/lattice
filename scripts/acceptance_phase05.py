#!/usr/bin/env python3
"""Phase 05 lifecycle, freshness, revision and recovery acceptance."""
from pathlib import Path
import json,os,subprocess,tempfile
from jsonschema import Draft202012Validator,FormatChecker
ROOT=Path(__file__).resolve().parents[1]
def valid(x,name):Draft202012Validator(json.loads((ROOT/'contracts/v1'/f'{name}.schema.json').read_text()),format_checker=FormatChecker()).validate(x)
def main():
 with tempfile.TemporaryDirectory(prefix='lattice-phase05-') as d:
  lab=Path(d);bin=lab/'lattice';subprocess.run(['go','build','-o',str(bin),'./cmd/lattice'],cwd=ROOT,check=True);subprocess.run([str(ROOT/'scripts/init_phase02_fixture.sh'),str(lab)],check=True,capture_output=True)
  env={**os.environ,'LATTICE_CONFIG':str(lab/'config.yaml')};calls=0
  def call(*args,error=None):
   nonlocal calls
   p=subprocess.run([str(bin),'--json',*map(str,args)],env=env,text=True,capture_output=True);calls+=1;v=json.loads(p.stdout);valid(v,'response');assert (p.returncode==0)==(error is None),(args,v,p.stderr)
   if error:assert v['error']['code']==error,(args,v)
   return v
  def git(repo,*args):return subprocess.run(['git','-C',str(lab/'source'/repo),*args],check=True,text=True,capture_output=True).stdout.strip()
  def snapshots(result):return {r['repositoryId']:r['snapshotId'] for r in result['data']['repositorySnapshots']}
  manifest=lab/'project/lattice.project.yaml';mapping=lab/'project/mappings/http.yaml'
  call('project','add',manifest);call('project','use','synthetic-platform')
  for repo in ('account-api','report-worker'):call('repository','set-path',repo,lab/'source'/repo)
  selected=call('project','status')['data']
  assert Path(selected['manifestPath']).resolve()==manifest.resolve()
  first=call('ingest','run');valid(first['data'],'ingest-result');base=first['knowledgeViewId']
  status=call('knowledge','status');valid(status['data'],'knowledge-status');assert all(r['freshness']=='current' and r['remoteNotChecked'] for r in status['data']['repositories']);assert status['data']['mappingFreshness']=='current'
  req=call('evidence','list')['data']['requests'][0];outbound=req['subjectId']
  # Editing a lookalike fixture does not change the registered project's freshness.
  other=lab/'unregistered/mappings/http.yaml';other.parent.mkdir(parents=True)
  other.write_text(mapping.read_text().replace('obs-pending',outbound).replace('status: proposed','status: accepted'))
  assert call('knowledge','status')['data']['mappingFreshness']=='current'
  original_mapping=mapping.read_text();assert original_mapping.count('obs-pending')==1 and original_mapping.count('status: proposed')==1
  mapping.write_text(original_mapping.replace('obs-pending',outbound).replace('status: proposed','status: accepted'))
  status=call('knowledge','status');assert status['knowledgeViewId']==base and status['data']['mappingFreshness']=='stale' and status['data']['staleMappings']==[]
  mapped=call('evidence','submit',mapping);assert mapped['data']['analyzedRepositories']==[] and sorted(mapped['data']['reusedRepositories'])==['account-api','report-worker']
  assert mapped['knowledgeViewId']!=base and snapshots(mapped)==snapshots(first)
  assert call('knowledge','status')['data']['mappingFreshness']=='current'
  # A new local branch changes the desired source SHA but not the active view until ingest.
  original=git('report-worker','symbolic-ref','--short','HEAD');git('report-worker','checkout','-qb','feature')
  worker=lab/'source/report-worker/client.go';worker.write_text(worker.read_text().replace('Get("/accounts")','Post("/accounts")'));git('report-worker','add','client.go');git('report-worker','commit','-qm','feature POST')
  feature_sha=git('report-worker','rev-parse','HEAD');git('report-worker','checkout','-q',original)
  text=manifest.read_text();head='desiredRef: HEAD';assert text.count(head)==2;last=text.rfind(head);manifest.write_text(text[:last]+'desiredRef: refs/heads/feature'+text[last+len(head):])
  before=call('knowledge','status');assert before['knowledgeViewId']==mapped['knowledgeViewId'] and before['data']['manifestFreshness']=='stale';worker_status={r['repositoryId']:r for r in before['data']['repositories']}['report-worker'];assert worker_status['freshness']=='stale' and worker_status['desiredRevision']==feature_sha
  assert call('source','show',outbound)['data']['sourceLine'].find('Get("/accounts")')>=0
  changed=call('ingest','run');assert changed['data']['analyzedRepositories']==['report-worker'] and changed['data']['reusedRepositories']==['account-api'];assert changed['data']['staleMappings']==['map-account-api'];assert changed['knowledgeViewId']!=mapped['knowledgeViewId']
  current=call('knowledge','status');assert current['data']['staleMappings']==['map-account-api'] and current['data']['manifestFreshness']=='current';assert all(r['freshness']=='current' for r in current['data']['repositories'])
  new_outbound=call('evidence','list')['data']['requests'][0]['subjectId'];assert new_outbound!=outbound
  call('mapping','validate',mapping,error='INVALID_MAPPING')
  revised_mapping=mapping.read_text();assert revised_mapping.count(outbound)==1
  mapping.write_text(revised_mapping.replace(outbound,new_outbound))
  pending=call('knowledge','status');assert pending['knowledgeViewId']==changed['knowledgeViewId'] and pending['data']['mappingFreshness']=='stale' and pending['data']['staleMappings']==[]
  submitted=call('evidence','submit',mapping);assert submitted['data']['analyzedRepositories']==[] and sorted(submitted['data']['reusedRepositories'])==['account-api','report-worker']
  assert snapshots(submitted)==snapshots(changed)
  after=call('knowledge','status');assert after['data']['mappingFreshness']=='current' and after['data']['staleMappings']==[]
  # Select the original branch via the shared desiredRef and reuse its retained snapshot.
  manifest.write_text(manifest.read_text().replace('desiredRef: refs/heads/feature','desiredRef: refs/heads/'+original))
  back=call('ingest','run');assert back['data']['analyzedRepositories']==[] and sorted(back['data']['reusedRepositories'])==['account-api','report-worker'];assert back['data']['staleMappings']==['map-account-api']
  assert call('storage','info')['data']['recoveryState']=='clean'
  # A malformed new source revision fails before activation; recovery keeps the old view.
  gateway=lab/'source/account-api/gateway.routes.yaml';gateway.write_text(gateway.read_text()+'routes: []\n');git('account-api','add','gateway.routes.yaml');git('account-api','commit','-qm','invalid gateway config')
  call('ingest','run',error='ANALYSIS_FAILED');assert call('storage','info')['knowledgeViewId']==back['knowledgeViewId']
  recovered=call('storage','recover');valid(recovered['data'],'recovery-result');assert recovered['data']['knowledgeViewId']==back['knowledgeViewId'] and recovered['data']['recoveryState']=='clean'
  assert call('knowledge','status')['knowledgeViewId']==back['knowledgeViewId']
  print(f'PASS Phase 05 acceptance: {calls} schema-validated CLI invocations; branch pins, separate freshness, incremental reuse, stale mapping, rollback and recovery')
if __name__=='__main__':main()
