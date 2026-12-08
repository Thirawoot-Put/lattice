#!/usr/bin/env python3
"""Phase 03 Go implementation knowledge acceptance on disposable Git repos."""
from pathlib import Path
import json,os,subprocess,tempfile
from jsonschema import Draft202012Validator,FormatChecker
ROOT=Path(__file__).resolve().parents[1]
def valid(x,name):Draft202012Validator(json.loads((ROOT/'contracts/v1'/f'{name}.schema.json').read_text()),format_checker=FormatChecker()).validate(x)
def main():
 with tempfile.TemporaryDirectory(prefix='lattice-phase03-') as d:
  lab=Path(d);bin=lab/'lattice';subprocess.run(['go','build','-o',str(bin),'./cmd/lattice'],cwd=ROOT,check=True);subprocess.run([str(ROOT/'scripts/init_phase02_fixture.sh'),str(lab)],check=True,capture_output=True)
  env={**os.environ,'LATTICE_CONFIG':str(lab/'config.yaml')};count=0
  def call(*args):
   nonlocal count
   p=subprocess.run([str(bin),'--json',*map(str,args)],env=env,text=True,capture_output=True);count+=1;assert p.returncode==0,(args,p.stdout,p.stderr);v=json.loads(p.stdout);valid(v,'response');return v
  call('project','add',lab/'project/lattice.project.yaml');call('project','use','synthetic-platform')
  for repo in ('account-api','report-worker'):call('repository','set-path',repo,lab/'source'/repo)
  ing=call('ingest','run');valid(ing['data'],'ingest-result')
  functions=call('query','search','go-function')['data']['items'];names={x['attributes']['name'] for x in functions};assert {'RegisterRoutes','listAccounts','loadAccount'}<=names
  for o in functions:valid(o,'observation')
  packages=call('query','search','go-package')['data']['items'];assert {x['attributes']['package'] for x in packages}>={'accountapi','reportworker'}
  assert any(x['attributes']['name']=='AccountRecord' for x in call('query','search','go-type')['data']['items'])
  assert any(x['attributes']['name']=='Account' for x in call('query','search','go-interface')['data']['items'])
  calls=call('query','search','go-call')['data']['items'];direct=[x for x in calls if x['attributes']['callee']=='loadAccount' and x['quality']=='known'];assert len(direct)==1
  detail=call('query','get',direct[0]['id']);valid(detail['data'],'query-result');r=detail['data']['resolution'];valid(r,'resolution');assert r['status']=='resolved' and r['targetId'] in {x['id'] for x in functions if x['attributes']['name']=='loadAccount'}
  src=call('source','show',direct[0]['id']);assert 'loadAccount()' in src['data']['sourceLine']
  unknown=[x for x in calls if x['quality']=='partial'];assert unknown
  assert all(x['sourceRevision'] in {y['sourceRevision'] for y in ing['data']['repositorySnapshots']} for x in functions+calls)
  print(f'PASS Phase 03 acceptance: {count} schema-validated CLI invocations; packages, functions, direct calls, source pins and partial selector calls')
if __name__=='__main__':main()
