from pathlib import Path as P
import re,zipfile,collections as C,xml.etree.ElementTree as E
mods=sorted(P('../Mods').glob('*/*.modinfo'))
import sys,hashlib,base64,json
archive=P(sys.argv[1])
assert hashlib.sha256(archive.read_bytes()).hexdigest()=='61ac20d2c069f9e76018df4c70a192c236cb9d9ba12a98b6839856294f668695'
z=zipfile.ZipFile(archive)
g=z.read('MP_MODSPACK/Override/CIV5Units.xml');l=z.read('MP_MODSPACK/Override/CIV5Units_Mongol.xml')
def parse(m):
 for node in E.parse(m).findall('.//UpdateDatabase'):
  f=m.parent/node.text
  if not f.exists():f=next(k for k in m.parent.rglob('*') if str(k).lower()==str(f).lower())
  if f.suffix.lower()=='.sql':continue
  b=f.read_bytes().decode('utf8','replace').lstrip('\ufeff')
  if '\x00' in b[:80]: b=f.read_bytes().decode('utf-16')
  try: t=E.fromstring(b)
  except Exception as e: print(f.name,e);continue
  yield from t
def fields(x):
 return {**x.attrib,**{c.tag:(c.text or '') for c in x}}
def sect(k):
 return g.split(b'\t<'+k.encode()+b'>\r\n\t\t<Delete />')[1].split(b'\t</'+k.encode()+b'> ')[0]
def rows(k):
 return re.findall(rb'\t\t<Row> \r\n.*?\t\t</Row>\r\n',sect(k),re.S)
def decode(r):
 return {k.decode():v.decode('utf8','replace') for k,v in re.findall(rb'<(\w+)>([^<]*)</',r)}
def normal(s):
 return {'false':'0','true':'1'}.get(s,s)
def match(d,check):return all(normal(d.get(k,''))==normal(v) for k,v in check.items())
# Development only. Decompose the authorised reference into reusable stock
# sections, conditional changes and row templates populated at build time.
assert len(mods)==9
ids=[E.parse(m).getroot().get('id').lower() for m in mods]
def enc(b):return base64.b64encode(b).decode()
bytable=C.defaultdict(list);tags={}; counts=C.Counter()
for i,m in enumerate(mods):
 if i==4:continue
 for t in parse(m):
  if t.tag.startswith('Language'):
   for node in t:
    tag=node.get('Tag') or node.find('Where').get('Tag')
    k=(t.tag.lower(),tag)
    assert k not in tags or tags[k]==i
    tags[k]=i
  elif t.tag!='Table':
   for r in t.findall('Row'):
    bytable[t.tag].append((i,counts[i,t.tag],fields(r)));counts[i,t.tag]+=1
blocks=[]
def store(i,on,off=b'',table='',index=0,first=0):
 assert b'\x01' not in on+off
 blocks.append(dict(Owner=ids[i],On=enc(on),Off=enc(off),Table=table,Index=index,First=first))
 return b'\x01'+str(len(blocks)-1).encode()+b'\x01'
# Source Row order is verified against the complete affected tail of each table.
game=g
for table,src in bytable.items():
 refs=rows(table)[-len(src):];assert len(src)==len(refs)
 new=b''
 for r,(i,idx,test) in zip(refs,src):
  d=decode(r)
  if not match(d,test):
   assert table=='ArtDefine_Landmarks' and abs(float(test['Scale'])-float(d['Scale']))<1e-12
   test.pop('Scale')
   assert match(d,test),(table,d,test)
  first=int(decode(refs[0]).get('ID',0))
  if 'ID' in d:r=r.replace(b'<ID>'+d['ID'].encode()+b'</ID>',b'<ID>\x02ID\x02</ID>')
  for k,v in test.items():
   if not v or v!=d.get(k):continue
   b=k.encode();tag=b'<'+b+b'>'
   assert r.count(tag)==1
   r=r.replace(tag+v.encode()+b'</',tag+b'\x02'+b+b'\x02</')
  if table=='Building_CultureChangePerPop':
   head=game.index(b'\t<Table name="Building_CultureChangePerPop">')
   end=game.index(b'\t</Building_CultureChangePerPop> \r\n\r\n')+len(b'\t</Building_CultureChangePerPop> \r\n\r\n')
   full=game[head:end];r=full.replace(refs[0],r)
   refs=[full]
  new+=store(i,r,table=table,index=idx,first=first)
 raw=b''.join(refs)
 assert game.count(raw)==1
 game=game.replace(raw,new)
# Pinned SQL migrations are data, never executed as arbitrary SQL.
sql=next(mods[0].parent.glob('SQL/Globals.sql')).read_bytes()
defs=re.findall(rb"VALUES\s*\(\s*'([^']+)'",sql,flags=re.I)
rr=[r for r in rows('Defines') if decode(r)['Name'].encode() in defs]
assert len(rr)==len(defs)==92
def switch(i,raw,off=b'',n=1):
 global game
 assert game.count(raw)==n,(i,raw[:170],game.count(raw))
 game=game.replace(raw,store(i,raw,off))
switch(0,b''.join(rr))
sql=next(mods[0].parent.glob('SQL/NewColumns.sql')).read_bytes()
columns=re.findall(rb'(?im)^ALTER TABLE\s+\w+\s+ADD\s+(\w+)',sql)
assert len(columns)==8
for k in columns:
 lines=list(set(re.findall(rb'\t\t<Column name="'+k+rb'"[^\n]*\n|\t\t\t<'+k+rb'>[^\n]*\n',game)))
 assert any(b'Column name' in r for r in lines)
 for r in sorted(lines):switch(0,r,n=game.count(r))
def replacefield(i,tab,typ,k,old,restore):
 r=next(r for r in rows(tab) if decode(r).get('Type')==typ)
 field=('\t\t\t<%s>%s</%s> \r\n'%(k,old,k)).encode()
 assert field in r
 val=field.replace(('>'+old+'<').encode(),('>'+restore+'<').encode()) if restore else b''
 global game
 wanted=b'<Type>'+typ.encode()+b'</Type>'
 start=game.index(wanted);end=game.index(b'</Row>',start)
 assert field in game[start:end]
 game=game[:start]+game[start:end].replace(field,val if i is None else store(i,field,val))+game[end:]
replacefield(0,'Technologies','TECH_EDUCATION','TechTrading','true','false')
replacefield(0,'Technologies','TECH_ASTRONOMY','MapTrading','true','false')
replacefield(2,'Resources','RESOURCE_SUGAR','ArtDefineTag','ART_DEF_RESOURCE_SUGAR_ALT','ART_DEF_RESOURCE_SUGAR')
replacefield(6,'Units','UNIT_SETTLER','ObsoleteTech','TECH_COMPASS','')
replacefield(None,'Eras','ERA_ANCIENT','StartingExploreUnits','1','0')
replacefield(None,'Eras','ERA_ANCIENT','StartingDefenseUnits','0','1')
switch(1,b'<UnitClassType>UNITCLASS_SUPERSETTLER</UnitClassType>',b'<UnitClassType>UNITCLASS_SETTLER</UnitClassType>',44)
# Replace operations are retained only for their owner. Omitted localisation
# overrides leave the engine's original text in effect.
def language(m):
 lang=m[1].decode().lower()
 def choose(r):
  i=tags.get((lang,r[1].decode()))
  if i is None:return r[0]
  return store(i,r[0])
 return re.sub(rb'\t\t<Replace Tag="([^"]+)"> \r\n.*?\t\t</Replace>\r\n',choose,m[0],flags=re.S)
text=re.sub(rb'\t<(Language_\w+)>\r\n.*?\t</\1>\r\n',language,l,flags=re.S)
assert text.count(b'\x01')>950
raw=z.read('MP_MODSPACK/UI/InGame.lua')
clean=raw.split(b'ContextPtr:LoadNewContext("convenientstart")')[0]
assert raw[len(clean):].count(b'ContextPtr:LoadNewContext(')==6
print(len(blocks),'blocks',len(bytable),'tables',sum(counts.values()),'rows')
with zipfile.ZipFile('offline.zip','w') as w:
 for name,b in [('game',game),('text',text),('blocks.json',json.dumps(blocks).encode()),('InGame.lua',clean),('CityView.lua',z.read('MP_MODSPACK/UI/CityView.lua'))]:
  w.writestr(zipfile.ZipInfo(name),b,compress_type=zipfile.ZIP_DEFLATED)

# Build-time compatibility data for complex transformations. Simple updates
# (including the scout) are parsed directly from the selected source.
catalog={'Empty':[f.filename.split('/',1)[1] for f in z.infolist() if f.filename.startswith('MP_MODSPACK/Override/') and not f.is_dir() and not f.file_size], 'Recipes':{}}
for i,marker in enumerate(['GAMEOPTION_NO_TECH_TRADING','UNIT_SUPERSETTLER','RESOURCE_COFFEE','BUILDING_STEELMILL',None,'BUILDINGCLASS_TCS_PUBLIC_BATHS','UNIT_PIONEER','UNIT_POPULATION']):
 if not marker:continue
 m=mods[i]
 meta=E.parse(m)
 paths={k.relative_to(m.parent).as_posix().lower():k for k in m.parent.rglob('*') if k.is_file()}
 files=sorted(n.text.replace(chr(92),'/').lower() for n in meta.findall('Files/File'))
 digest=hashlib.sha256(''.join(hashlib.sha256(paths[k].read_bytes()).hexdigest()+'  '+k+chr(10) for k in files).encode()).hexdigest()
 actions=[n.text for n in meta.findall('.//UpdateDatabase')]
 hooks=[n.get('file') for n in meta.findall('.//EntryPoint')]
 catalog['Recipes'][digest]=dict(Owner=ids[i],Marker=marker,Actions=actions,Hooks=hooks)
P('catalog.json').write_text(json.dumps(catalog,indent=1,sort_keys=True))
