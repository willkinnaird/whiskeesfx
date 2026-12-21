"""Write the Moss drawings for the app: ui/planes/<key>-<view>.svg + ui/planes/index.json (how to place dots)."""
import sys, json, os, subprocess
import os; sys.path.insert(0,os.path.dirname(os.path.abspath(__file__))); from render import views; from styles import STYLES; from geom import airbus, b738, ideal_airbus, ideal_b738, b777, ideal_b777, a350, ideal_a350, b37m, ideal_b37m, l1011, ideal_l1011
out=sys.argv[1]; os.makedirs(out,exist_ok=True)
moss=dict(STYLES[0])
keys={}; ideals={}
for m in ('a319','a320','a321'):
    for tip in ('sharklets','fences'):
        for eng in ('cfm','iae'):
            t=tip[:-1] if tip=='sharklets' else 'fence'
            keys[f'{m}-{tip}-{eng}']=airbus(m.upper(), t, eng); ideals[f'{m}-{tip}-{eng}']=ideal_airbus(m.upper(), t, eng)
for w in ('ssw','bw'): keys[f'b738-{w}']=b738(w); ideals[f'b738-{w}']=ideal_b738(w)
for k,m in (('b777-300er','300er'),('b777-f','f')): keys[k]=b777(m); ideals[k]=ideal_b777(m)
for k,m in (('a350-900','900'),('a350-1000','1000')): keys[k]=a350(m); ideals[k]=ideal_a350(m)
keys['b737-8']=b37m(); ideals['b737-8']=ideal_b37m()
keys['l1011-500']=l1011(); ideals['l1011-500']=ideal_l1011()
idx={}
for k,g in keys.items():
    u='m'+k.replace('-','')
    sd,fd,td,TR=views(g,moss,{},u)
    defs=''.join(moss['g'](u))+f'<filter id="{u}blur" x="-10%" y="-200%" width="120%" height="500%"><feGaussianBlur stdDeviation="4"/></filter>'
    for name,(body,W,H) in (('side',sd),('front',fd),('top',td)):
        svg=f'<svg xmlns="http://www.w3.org/2000/svg" width="{W}" height="{H}" viewBox="0 0 {W} {H}"><defs>{defs}</defs>{body}</svg>'
        svg=svg.replace('stroke-width="0" ','')
        open(f'{out}/{k}-{name}.svg','w').write(svg)
    TR['main_x']=g['main_x']; TR['L']=g['L']; TR['pts']={k:[round(v,2) for v in p] for k,p in ideals[k].items()}
    idx[k]={v:({kk:round(x,2) for kk,x in d.items()} if v in ('side','front','top') else d) for v,d in TR.items()}
json.dump(idx,open(f'{out}/index.json','w'),separators=(',',':'))
print(len(keys),'drawings', sum(os.path.getsize(f'{out}/{f}') for f in os.listdir(out))//1024,'KB')
