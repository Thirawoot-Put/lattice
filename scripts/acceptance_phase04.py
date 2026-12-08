#!/usr/bin/env python3
"""Phase 04 integration observations and candidate resolution acceptance."""
from pathlib import Path
import json,os,subprocess,tempfile
from jsonschema import Draft202012Validator,FormatChecker
ROOT=Path(__file__).resolve().parents[1]
def valid(x,name):Draft202012Validator(json.loads((ROOT/'contracts/v1'/f'{name}.schema.json').read_text()),format_checker=FormatChecker()).validate(x)
def main():
 with tempfile.TemporaryDirectory(prefix='lattice-phase04-') as d:
  lab=Path(d);bin=lab/'lattice';subprocess.run(['go','build','-o',str(bin),'./cmd/lattice'],cwd=ROOT,check=True);subprocess.run([str(ROOT/'scripts/init_phase02_fixture.sh'),str(lab)],check=True,capture_output=True)
  env={**os.environ,'LATTICE_CONFIG':str(lab/'config.yaml')};count=0
  def call(*args):
   nonlocal count
   p=subprocess.run([str(bin),'--json',*map(str,args)],env=env,text=True,capture_output=True);count+=1;assert p.returncode==0,(args,p.stdout,p.stderr);v=json.loads(p.stdout);valid(v,'response');return v
  def git(repo,*args):subprocess.run(['git','-C',str(lab/'source'/repo),*args],check=True,capture_output=True)
  call('project','add',lab/'project/lattice.project.yaml');call('project','use','synthetic-platform')
  for repo in ('account-api','report-worker'):call('repository','set-path',repo,lab/'source'/repo)
  call('ingest','run')
  kinds={k:call('query','search',k)['data']['items'] for k in ('sql-operation','redis-operation','kafka-operation','gateway-route','http-route')}
  for items in kinds.values():
   assert items
   for item in items:valid(item,'observation')
  assert any(x['attributes'].get('table')=='accounts' and x['attributes'].get('columns')==['id','balance'] and x['quality']=='known' for x in kinds['sql-operation'])
  assert any(x['quality']=='partial' for x in kinds['sql-operation'])
  assert any(x['attributes'].get('keyPattern')=='account:42' for x in kinds['redis-operation'])
  assert any(x['quality']=='partial' for x in kinds['redis-operation'])
  gateway=kinds['gateway-route'][0];assert gateway['attributes']['publicPath']=='/v1/accounts' and gateway['attributes']['upstreamPath']=='/accounts'
  route=kinds['http-route'][0];gr=call('query','get',gateway['id'])['data']['resolution'];valid(gr,'resolution');assert gr['status']=='resolved' and gr['targetId']==route['id']
  assert any(x['id']==route['id'] for x in call('query','forward',gateway['id'])['data']['nodes'])
  producer=[x for x in kinds['kafka-operation'] if x['attributes']['direction']=='producer'][0];pr=call('query','get',producer['id'])['data']['resolution'];valid(pr,'resolution');assert pr['status']=='unresolved' and pr['candidateIds'] and 'targetId' not in pr
  # Add another matching route: gateway target must become ambiguous, never guessed.
  routes=lab/'source/account-api/routes.go';routes.write_text(routes.read_text()+'\nfunc Extra(router chi.Router) { router.Get("/accounts", listAccounts) }\n');git('account-api','add','routes.go');git('account-api','commit','-qm','duplicate endpoint')
  changed=call('ingest','run');assert changed['data']['analyzedRepositories']==['account-api'] and changed['data']['reusedRepositories']==['report-worker']
  gateway=call('query','search','gateway-route')['data']['items'][0];amb=call('query','get',gateway['id'])['data']['resolution'];assert amb['status']=='ambiguous' and len(amb['candidateIds'])==2 and 'targetId' not in amb
  # A second consumer makes the topic candidate set ambiguous.
  events=lab/'source/report-worker/events.go';events.write_text(events.read_text()+'\nfunc readerTwo() *kafka.Reader { return kafka.NewReader(kafka.ReaderConfig{Topic: "account.changed"}) }\n');git('report-worker','add','events.go');git('report-worker','commit','-qm','second topic consumer')
  call('ingest','run');producers=[x for x in call('query','search','kafka-operation')['data']['items'] if x['attributes']['direction']=='producer'];assert producers
  r=call('query','get',producers[0]['id'])['data']['resolution'];assert r['status']=='ambiguous' and len(r['candidateIds'])>=2 and 'targetId' not in r
  print(f'PASS Phase 04 acceptance: {count} schema-validated CLI invocations; SQL, Redis, Kafka, gateway evidence and explicit candidates/ambiguity')
if __name__=='__main__':main()
