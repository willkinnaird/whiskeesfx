import sys, json
import os; sys.path.insert(0,os.path.dirname(os.path.abspath(__file__))); from geom import *

def gear_side(g,T,s,c):
    o=''
    for name,(x,r,_,top) in g['gear_side'].items():
        a=T((x-0.1,top)); axl=g.get('axles',{}).get(name,[0])
        o+=f'<rect x="{a[0]:.1f}" y="{a[1]:.1f}" width="{0.2*s:.1f}" height="{(top-r)*s:.1f}" fill="{c["strut"]}" stroke="{c.get("gstroke","none")}" stroke-width="{c.get("sw",0)}"/>'
        if len(axl)>1:
            p0=T((x+min(axl),r)); p1=T((x+max(axl),r))
            o+=f'<rect x="{p0[0]:.1f}" y="{p0[1]-0.09*s:.1f}" width="{p1[0]-p0[0]:.1f}" height="{0.18*s:.1f}" fill="{c["strut"]}"/>'
        for dxa in axl:
            b=T((x+dxa,r))
            o+=f'<circle cx="{b[0]:.1f}" cy="{b[1]:.1f}" r="{r*s:.1f}" fill="{c["tyre"]}" stroke="{c.get("gstroke","none")}" stroke-width="{c.get("sw",0)}"/><circle cx="{b[0]:.1f}" cy="{b[1]:.1f}" r="{r*s*0.45:.1f}" fill="{c["hub"]}"/>'
    return o

def points_for(pid):
    d=json.load(open('/tmp/points_dump.json'))[pid]
    return {k:v for k,v in d.items() if not k.startswith('_') and not k.startswith('fx_')}

def views(g, st, pts, uid):
    """return (side_svg, front_svg, top_svg, sizes) in style st"""
    c=st['c']; F=lambda k: f'url(#{uid}{k})' if c.get(k,'').startswith('grad') else c.get(k,'none')
    sw=st.get('sw',1.2); stroke=c.get('stroke','none')
    def P(runs,T,fill,w=None):
        return f'<path d="{path(runs,T)}" fill="{fill}" stroke="{stroke}" stroke-width="{sw if w is None else w}" stroke-linejoin="round"/>'
    L=g['L']
    # ---------- side
    XM=max(L, max(p[0] for r in g['ht_top'] for p in r)); s=920/XM; ox=18; oy=(g['top']+0.5)*s; W=int(XM*s+2*ox); H=int(oy+16)
    T=lambda p:(ox+p[0]*s, oy-p[1]*s)
    o=''
    if st.get('shadow'): o+=f'<ellipse cx="{ox+L*0.5*s}" cy="{oy}" rx="{L*0.47*s}" ry="5" fill="{st["shadow"]}" filter="url(#{uid}blur)"/>'
    if st.get('ground'): o+=f'<line x1="0" x2="{W}" y1="{oy}" y2="{oy}" stroke="{st["ground"]}" stroke-dasharray="6 6"/>'
    o+=P(g['ht_side'],T,F('ht'))
    o+=P(g['fin_side'],T,F('fin'))
    o+=P(g['fus_side'],T,F('fus'))
    o+=P(g['belly_side'],T,F('belly'))
    for runs,fk in g.get('extra_side',[]): o+=P(runs,T,F(fk))
    if st.get('details'):
        dc=c['detail']
        x0,x1,h=g['windows'] or (0,0,0); xx=x0
        while xx<x1:
            if all(abs(xx-d)>0.6 for d,_ in g['doors']):
                a=T((xx,h)); o+=f'<rect x="{a[0]-0.09*s:.1f}" y="{a[1]-0.14*s:.1f}" width="{0.18*s:.1f}" height="{0.28*s:.1f}" rx="{0.09*s:.1f}" fill="{dc}"/>'
            xx+=0.53
        for d,k in g['doors']:
            hh=(1.85 if k=='d' else 1.0); dh=(g['windows'] or (0,0,g.get('door_h',4.55)))[2]-0.95; a=T((d-0.4 if k=='d' else d-0.25, dh+hh))
            o+=f'<rect x="{a[0]:.1f}" y="{a[1]:.1f}" width="{(0.8 if k=="d" else 0.5)*s:.1f}" height="{hh*s:.1f}" rx="3" fill="none" stroke="{dc}" stroke-width="1"/>'
        o+=P(g['cockpit'],T,c.get('glass',dc),0)
        if g.get('cargo_door'):
            a0,a1,h0,h1=g['cargo_door']; p=T((a0,h1))
            o+=f'<rect x="{p[0]:.1f}" y="{p[1]:.1f}" width="{(a1-a0)*s:.1f}" height="{(h1-h0)*s:.1f}" rx="3" fill="none" stroke="{dc}" stroke-width="1"/>'
    if st.get('hilite'):  # specular line along the crown
        o+=f'<path d="{path([g["fus_side"][0][3:12]],lambda p:T((p[0],p[1]-0.32)),False)}" fill="none" stroke="{st["hilite"]}" stroke-width="2.2" stroke-linecap="round" opacity=".55"/>'
    o+=P(g['wing_side'],T,F('wing'))
    o+=P(g['pylon_side'],T,F('pylon'))
    o+=P(g['nac_side'],T,F('nac'))
    o+=P(g['plug_side'],T,F('plug'))
    o+=gear_side(g,T,s,c)
    if st.get('construct'):
        cc=st['construct']
        for x in range(0,int(L)+1,2):
            a=T((x,0)); o+=f'<line x1="{a[0]}" x2="{a[0]}" y1="{oy+4}" y2="{oy+10 if x%10 else oy+14}" stroke="{cc}"/>'
        a=T((0,3.85)); b=T((L,3.85)); o+=f'<line x1="{a[0]}" y1="{a[1]}" x2="{b[0]}" y2="{b[1]}" stroke="{cc}" stroke-dasharray="14 4 2 4" opacity=".7"/>'
    def dot(p, ring=True):
        r=st['dotr']; return f'<circle cx="{p[0]:.1f}" cy="{p[1]:.1f}" r="{r}" fill="{c["dot"]}" stroke="{c["dotring"]}" stroke-width="2"/>'
    dx=lambda v:(13.81-v[2]+g.get('dz',0), v[1]+2.9)
    TR={'side':dict(s=s,ox=ox,oy=oy,W=W,H=H)}
    side=o+''.join(dot(T(dx(v))) for v in pts.values())
    side=(side,W,H)
    # ---------- front
    SP=g['span']+0.4; s=620/(2*SP); cx=SP*s+6; oy=(g['top']+0.4)*s; Wf=int(2*SP*s+12); Hf=int(oy+14)
    T=lambda p:(cx+p[0]*s, oy-p[1]*s); Tm=lambda p:(cx-p[0]*s, oy-p[1]*s)
    o=''
    if st.get('shadow'): o+=f'<ellipse cx="{cx}" cy="{oy}" rx="{8*s}" ry="5" fill="{st["shadow"]}" filter="url(#{uid}blur)"/>'
    if st.get('ground'): o+=f'<line x1="0" x2="{Wf}" y1="{oy}" y2="{oy}" stroke="{st["ground"]}" stroke-dasharray="6 6"/>'
    for TT in (T,Tm): o+=P(g['fin_front'],TT,F('fin'))
    for TT in (T,Tm): o+=P(g['ht_front'],TT,F('ht'))
    for TT in (T,Tm): o+=P(g['wing_front'],TT,F('wingf'))
    fx,fy,rx,ry=g['fus_front']; a=T((fx,fy))
    o+=f'<ellipse cx="{a[0]}" cy="{a[1]}" rx="{rx*s}" ry="{ry*s}" fill="{F("fusf")}" stroke="{stroke}" stroke-width="{sw}"/>'
    bx,by,brx,bry=g['belly_front']; a=T((bx,by))
    o+=f'<ellipse cx="{a[0]}" cy="{a[1]}" rx="{brx*s}" ry="{bry*s}" fill="{F("belly")}" stroke="{stroke}" stroke-width="{sw}"/>'
    if g.get('eng2_front'):  # a centre engine's intake, above the fuselage
        nx,ny,nr,fr=g['eng2_front']; a=T((nx,ny))
        o+=f'<circle cx="{a[0]}" cy="{a[1]}" r="{nr*s}" fill="{F("nacf")}" stroke="{stroke}" stroke-width="{sw}"/><circle cx="{a[0]}" cy="{a[1]}" r="{fr*s}" fill="{F("fan")}"/><circle cx="{a[0]}" cy="{a[1]}" r="{0.18*s}" fill="{c["hub"]}"/>'
    if st.get('details'):  # windscreen
        a=T((0,g.get('ws_h',4.55))); o+=f'<path d="M{a[0]-1.45*s:.1f} {a[1]+0.1*s:.1f} Q{a[0]:.1f} {a[1]-0.55*s:.1f} {a[0]+1.45*s:.1f} {a[1]+0.1*s:.1f} L{a[0]+1.2*s:.1f} {a[1]+0.45*s:.1f} Q{a[0]:.1f} {a[1]+0.05*s:.1f} {a[0]-1.2*s:.1f} {a[1]+0.45*s:.1f} Z" fill="{c.get("glass",c["detail"])}"/>'
    for TT in (T,Tm):
        o+=P(g['pylon_front'],TT,F('pylon'))
        nx,ny,nr,fr=g['nac_front']; a=TT((nx,ny))
        o+=f'<circle cx="{a[0]}" cy="{a[1]}" r="{nr*s}" fill="{F("nacf")}" stroke="{stroke}" stroke-width="{sw}"/>'
        o+=f'<circle cx="{a[0]}" cy="{a[1]}" r="{fr*s}" fill="{F("fan")}"/><circle cx="{a[0]}" cy="{a[1]}" r="{0.22*s}" fill="{c["hub"]}"/>'
        for lx,r in g['main_front']:
            a=TT((lx,r)); o+=f'<rect x="{a[0]-0.24*s:.1f}" y="{a[1]-r*s:.1f}" width="{0.48*s:.1f}" height="{2*r*s:.1f}" rx="{0.22*s:.1f}" fill="{c["tyre"]}"/>'
        mx,mr,top=g['main_strut']; a=TT((mx-0.09,top)); o+=f'<rect x="{min(a[0],TT((mx+0.09,top))[0]):.1f}" y="{a[1]:.1f}" width="{0.18*s:.1f}" height="{(top-mr)*s:.1f}" fill="{c["strut"]}"/>'
        for lx,r in g['nose_front']:
            a=TT((lx,r)); o+=f'<rect x="{a[0]-0.14*s:.1f}" y="{a[1]-r*s:.1f}" width="{0.28*s:.1f}" height="{2*r*s:.1f}" rx="{0.12*s:.1f}" fill="{c["tyre"]}"/>'
    a=T((-0.06,1.7)); o+=f'<rect x="{a[0]:.1f}" y="{a[1]:.1f}" width="{0.12*s:.1f}" height="{1.33*s:.1f}" fill="{c["strut"]}"/>'
    if st.get('construct'):
        cc=st['construct']; o+=f'<line x1="{cx}" x2="{cx}" y1="0" y2="{oy}" stroke="{cc}" stroke-dasharray="14 4 2 4" opacity=".7"/>'
    front=o+''.join(dot(T((v[0],v[1]+2.9))) for v in pts.values())
    front=(front,Wf,Hf); TR['front']=dict(s=s,cx=cx,oy=oy,W=Wf,H=Hf)
    # ---------- top
    SP=g['span']+0.3; s=420/max(XM+0.5, 2*SP); ox=10; cy=SP*s; Wt=int(XM*s+20); Ht=int(2*SP*s+4)
    T=lambda p:(ox+p[0]*s, cy-p[1]*s)
    o=''
    for k,fk in [('nac_top','nact'),('wing_top','wingt'),('ht_top','ht'),('fus_top','fust'),('eng2_top','nact'),('fin_top','fin')]:
        if k not in g: continue
        if k in ('fus_top','eng2_top'):
            o+=P(g[k]+mirror(g[k]),T,F(fk))
        else:
            o+=P(g[k],T,F(fk))+P(mirror(g[k]),T,F(fk))
    if st.get('construct'):
        cc=st['construct']; o+=f'<line x1="0" x2="{Wt}" y1="{cy}" y2="{cy}" stroke="{cc}" stroke-dasharray="14 4 2 4" opacity=".7"/>'
    top=o+''.join(dot(T((dx(v)[0],v[0]))) for v in pts.values())
    TR['top']=dict(s=s,ox=ox,cy=cy,W=Wt,H=Ht)
    return side,front,(top,Wt,Ht),TR
