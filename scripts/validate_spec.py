#!/usr/bin/env python3
"""Read-only structural validation. Human semantic approval is separate."""
from pathlib import Path
import json,re
import yaml
from jsonschema import Draft202012Validator as V, FormatChecker
P=Path(__file__).resolve().parents[1]
C=P/'contracts/v1'
def check(c,msg):
 if not c:raise AssertionError(msg)
class UniqueKeyLoader(yaml.SafeLoader):
 def construct_mapping(self,node,deep=False):
  out={}
  for key_node,value_node in node.value:
   key=self.construct_object(key_node,deep=deep)
   if key in out:raise ValueError('duplicate YAML key: '+str(key))
   out[key]=self.construct_object(value_node,deep=deep)
  return out
def y(path):return yaml.load((P/path).read_text(),Loader=UniqueKeyLoader)
def schema(name):return json.loads((C/(name+'.schema.json')).read_text())
def ok(data,name):V(schema(name),format_checker=FormatChecker()).validate(data)
def bad(data,name):check(not V(schema(name),format_checker=FormatChecker()).is_valid(data),'negative fixture accepted: '+name)
ss=list((P/'contracts').glob('v*/*.schema.json'))
for path in ss:
 s=json.loads(path.read_text());V.check_schema(s)
 check(s['$schema']=='https://json-schema.org/draft/2020-12/schema','draft: '+path.name)
 check(s['$id'].endswith('/'+path.name),'schema id: '+path.name)
D=y('docs/decisions/registry.yaml');R=y('docs/requirements/registry.yaml');F=y('docs/features/registry.yaml');A=y('docs/acceptance/registry.yaml')
for obj,name in [(D,'decision-registry'),(R,'requirement-registry'),(F,'feature-registry'),(A,'acceptance-registry')]:ok(obj,name)
d,r,f,a=D['decisions'],R['requirements'],F['features'],A['criteria']
check([x['id'] for x in d]==[f'D-{n:03}' for n in range(1,229)],'decision sequence')
check(sum(x['status']=='confirmed' for x in d)==225,'confirmed count')
check({x['id'] for x in d if x['status']=='deferred'}=={'D-041','D-042','D-051'},'deferred IDs')
dm={x['id']:x for x in d};rm={x['id']:x for x in r};fm={x['id']:x for x in f};am={x['id']:x for x in a}
for label,items,mapping in [('requirements',r,rm),('features',f,fm),('criteria',a,am)]:check(len(items)==len(mapping),'duplicate '+label)
for x in d:
 audit=x.get('behavioralAudit')
 check(bool(audit),'missing behavioral audit '+x['id'])
 for section in audit['normativeSections']:
  check(('### '+section) in (P/'docs/technical-specification.md').read_text(),'missing normative section '+x['id']+' '+section)
 if audit['classification']=='insufficiently_specified':check(bool(audit['missingInformation']),'missing gap detail '+x['id'])
 check(bool(x['requirementIds']) or x['coverage']=='insufficient','uncovered '+x['id'])
 for id in x['requirementIds']:check(id in rm and x['id'] in rm[id]['decisionIds'],'decision -> requirement '+x['id'])
feature_requirements={id for feature in f for id in feature['requirementIds']}
for x in r:
 if x['kind']!='deferred':check(x['id'] in feature_requirements,'requirement lacks feature/review coverage '+x['id'])
 for id in x['decisionIds']:check(id in dm,'requirement -> decision '+x['id'])
for x in f:
 for rid in x['requirementIds']:
  check(bool(set(x['decisionIds']) & set(rm[rid]['decisionIds'])),'feature requirement has no shared decision '+x['id']+' '+rid)
 if x['status']=='planned':
  check(x['implementationCompleteness']=='none' and x['verificationState']=='none' and x['runtimeAvailability']=='unknown' and not x['implementationRefs'] and not x['verificationRefs'] and not x['implementationEvidence'] and not x['acceptanceEvidence'],'false planned feature evidence '+x['id'])
 elif x['status'] in ('implemented','verified'):
  check(x['implementationCompleteness']=='complete' and x['verificationState'] in ('partial','verified') and (x['status']!='verified' or x['verificationState']=='verified') and x['runtimeAvailability']=='available' and bool(x['implementationRefs']) and bool(x['verificationRefs']),'implemented feature lacks evidence '+x['id'])
 elif x['status']=='in_progress':
  check(x['implementationCompleteness']=='partial' and bool(x['implementationRefs']) and bool(x['verificationRefs']),'partial feature lacks evidence '+x['id'])
 for ref in x['implementationRefs']+x['verificationRefs']:
  check((P/ref).is_file(),'missing implementation/verification ref '+ref)
 for key in ['implementationEvidence','acceptanceEvidence']:
  if x[key]:check((P/x[key].split('#')[0]).is_file(),'missing evidence '+x[key])
 for key,known in [('decisionIds',dm),('requirementIds',rm),('dependencies',fm),('acceptanceCriteriaIds',am)]:
  for id in x[key]:check(id in known,'feature '+x['id']+' -> '+id)
 check(bool(x['acceptanceCriteriaIds']),'missing AC '+x['id'])
 for id in x['acceptanceCriteriaIds']:check(am[id]['featureId']==x['id'],'AC owner '+id)
 for path in x['specificationRefs']+x['publicInterfaces']+x['documentationRefs']+[x['contract']]:check((P/path).is_file(),'file ref '+path)
for x in a:
 check(x['featureId'] in fm,'AC feature '+x['id'])
 if x['status']=='planned':check(not x['evidenceRefs'],'planned AC has evidence '+x['id'])
 if x['status']=='in_progress':check(bool(x['evidenceRefs']),'in-progress AC lacks evidence '+x['id'])
 for ref in x['evidenceRefs']:check((P/ref.split('#')[0]).is_file(),'missing AC evidence '+ref)
 for id in x['requirementIds']:
  check(id in rm,'AC requirement '+id)
  check(id in fm[x['featureId']]['requirementIds'],'AC requirement not linked to feature '+x['id']+' '+id)
seen=set();active=set()
def visit(id):
 check(id not in active,'dependency cycle '+id)
 if id in seen:return
 active.add(id)
 for dep in fm[id]['dependencies']:visit(dep)
 active.remove(id);seen.add(id)
for id in fm:visit(id)
manifest=y('examples/synthetic-platform/lattice.project.yaml')
ok(manifest,'project-manifest')
for rel in manifest.get('mappings',[]):check((P/'examples/synthetic-platform'/rel).is_file(),'manifest mapping ref '+rel)
bad(y('examples/contracts/invalid/missing-ref.project-manifest.yaml'),'project-manifest')
ok(y('examples/synthetic-platform/mappings/http.yaml'),'mapping')
def manifest_semantics(m):
 ids=[r['id'] for r in m['repositories']]
 if len(ids)!=len(set(ids)):return False
 for rel in m.get('mappings',[])+m.get('curatedKnowledge',[]):
  q=Path(rel)
  if q.is_absolute() or '..' in q.parts:return False
 return True
check(manifest_semantics(manifest),'synthetic manifest semantics')
try:
 y('examples/contracts/invalid/duplicate-key.project-manifest.yaml')
 check(False,'duplicate YAML key accepted')
except ValueError:pass
for name in ['duplicate-repo.project-manifest.yaml','path-escape.project-manifest.yaml']:
 obj=y('examples/contracts/invalid/'+name)
 ok(obj,'project-manifest')
 check(not manifest_semantics(obj),'invalid YAML semantic fixture accepted: '+name)
positive=negative=0
for path in (P/'examples/contracts').rglob('*.json'):
 name=path.name;kind=next((x for x in ['project-status','storage-info','doctor','query','response','resolution','evidence-request'] if x in name),None)
 check(kind is not None,'fixture kind '+name)
 if path.parent.name=='valid':
  obj=json.loads(path.read_text());ok(obj,kind)
  if kind=='response' and obj.get('ok') and obj.get('operation') in {'project.status':'project-status','doctor':'doctor','storage.info':'storage-info'}:
   ok(obj['data'],{'project.status':'project-status','doctor':'doctor','storage.info':'storage-info'}[obj['operation']])
  positive+=1
 elif path.parent.name=='invalid':bad(json.loads(path.read_text()),kind);negative+=1
 else:check(False,'fixture group '+name)
for path in P.rglob('*.md'):
 body=path.read_text()
 for dest in re.findall(r'\[[^\]]*\]\(([^)]+)\)',body):
  if '://' not in dest and not dest.startswith('#'):check((path.parent/dest.split('#')[0]).exists(),'broken link '+str(path)+' '+dest)
 check(not re.search(r'registry\.json|lattice\.project\.json|mappings/http\.json',body),'stale human JSON '+str(path))
road=(P/'docs/roadmap.md').read_text()
for n in range(12):check(f'Phase {n:02}' in road,'phase '+str(n))
for x in f:check(x['id'] in road,'roadmap feature '+x['id'])
from collections import Counter
print(f'PASS {len(ss)} schemas; {len(d)} decisions; {len(r)} requirements; {len(f)} features {dict(Counter(x["status"] for x in f))}; {len(a)} ACs {dict(Counter(x["status"] for x in a))}; {positive} positive/{negative} negative JSON fixtures; 2 positive/4 negative YAML fixtures; references; dependency DAG; phases 00-11')
