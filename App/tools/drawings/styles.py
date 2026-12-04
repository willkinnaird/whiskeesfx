import sys, subprocess
import os; sys.path.insert(0,os.path.dirname(os.path.abspath(__file__))); from render import *; from geom import airbus

def lin(id_, stops, vert=True):
    x2,y2=('0','1') if vert else ('1','0')
    return f'<linearGradient id="{id_}" x1="0" y1="0" x2="{x2}" y2="{y2}">'+''.join(f'<stop offset="{o}" stop-color="{c}"/>' for o,c in stops)+'</linearGradient>'
def rad(id_, stops, fx=.38, fy=.32):
    return f'<radialGradient id="{id_}" cx=".5" cy=".5" r=".6" fx="{fx}" fy="{fy}">'+''.join(f'<stop offset="{o}" stop-color="{c}"/>' for o,c in stops)+'</radialGradient>'

def body(a,b,c_,d): return [(0,a),(0.35,b),(0.7,c_),(1,d)]

STYLES=[
 dict(name='1 · Moss', note='Brand green airframe, soft top light, cream highlight', bg='#1B241F', fg='#EFEADF', sub='#A4AE9F',
  sw=1, details=True, hilite='#EAF3EC', shadow='#000', ground='#36463D', dotr=6,
  c=dict(stroke='#14271F', fus='grad', fusf='grad', fust='grad', fin='grad', ht='grad', wing='grad', wingf='grad', wingt='grad', belly='grad',
         nac='grad', nacf='grad', nact='grad', pylon='#2A5242', plug='#1F3D31', fan='grad', hub='#C9D3CB', tyre='#0E1511', strut='#7F8F85',
         detail='#1F3D31', glass='#0F1F18', dot='#E07B52', dotring='#FFF6EC'),
  g=lambda u:[lin(u+'fus',body('#6FA488','#3F7A5F','#2F5D4A','#1A3328')), rad(u+'fusf',[(0,'#7DB396'),(0.6,'#3A7058'),(1,'#1B3529')]),
    lin(u+'fust',[(0,'#2F5D4A'),(0.5,'#5E9A7D'),(1,'#2F5D4A')]), lin(u+'fin',[(0,'#3E7A60'),(1,'#24493A')]),lin(u+'ht',[(0,'#4C8A6D'),(1,'#25493A')]),
    lin(u+'wing',[(0,'#8CC4A6'),(1,'#3B7258')]),lin(u+'wingf',[(0,'#5E9A7D'),(1,'#284E3E')]),lin(u+'wingt',[(0,'#5E9A7D'),(1,'#3E7A60')],False),
    lin(u+'belly',[(0,'#2F5D4A'),(1,'#183025')]),lin(u+'nac',body('#B9C9BF','#8BA196','#5B7468','#33453C')),rad(u+'nacf',[(0,'#C4D2C8'),(0.75,'#7E978A'),(1,'#41574C')]),
    lin(u+'nact',[(0,'#5B7468'),(0.5,'#A8BBAF'),(1,'#5B7468')]), rad(u+'fan',[(0,'#3A4A42'),(1,'#0F1813')],.5,.5)]),
 dict(name='2 · Porcelain', note='Pale scale-model look on the light theme, green tail', bg='#F4F1EA', fg='#1F2A24', sub='#5E6B63',
  sw=1.1, details=True, hilite='#FFFFFF', shadow='#9C9584', ground='#D6CFBF', dotr=6,
  c=dict(stroke='#9AA39B', fus='grad', fusf='grad', fust='grad', fin='grad', ht='grad', wing='grad', wingf='grad', wingt='grad', belly='grad',
         nac='grad', nacf='grad', nact='grad', pylon='#D9DDD6', plug='#8C948D', fan='grad', hub='#E9ECE7', tyre='#2B312D', strut='#A7AEA8',
         detail='#7F8A84', glass='#3A4A42', dot='#2F5D4A', dotring='#FFFFFF'),
  g=lambda u:[lin(u+'fus',body('#FFFFFF','#F6F5F0','#E3E2DA','#BDBEB5')), rad(u+'fusf',[(0,'#FFFFFF'),(0.65,'#ECEBE4'),(1,'#BEBFB6')]),
    lin(u+'fust',[(0,'#D8D8CF'),(0.5,'#FFFFFF'),(1,'#D8D8CF')]), lin(u+'fin',[(0,'#3E7A60'),(1,'#2F5D4A')]),lin(u+'ht',[(0,'#F2F1EB'),(1,'#C9CAC1')]),
    lin(u+'wing',[(0,'#FBFBF7'),(1,'#D2D3CA')]),lin(u+'wingf',[(0,'#F4F4EE'),(1,'#C4C5BC')]),lin(u+'wingt',[(0,'#E7E7E0'),(1,'#FAFAF6')],False),
    lin(u+'belly',[(0,'#E3E2DA'),(1,'#B4B5AC')]),lin(u+'nac',body('#F3F2EC','#DADBD3','#B9BCB3','#8E938C')),rad(u+'nacf',[(0,'#FFFFFF'),(0.75,'#D5D7CF'),(1,'#9DA29A')]),
    lin(u+'nact',[(0,'#B9BCB3'),(0.5,'#F3F2EC'),(1,'#B9BCB3')]), rad(u+'fan',[(0,'#4E5A53'),(1,'#1B211E')],.5,.5)]),
 dict(name='3 · Drafting table', note='Technical-drawing feel: mint lines, faint fill, panel detail', bg='#1F3329', fg='#DDEBE2', sub='#A9D6BE',
  sw=1.4, details=True, ground='#A9D6BE55', dotr=6, construct='#A9D6BE55',
  c=dict(stroke='#A9D6BE', fus='grad', fusf='grad', fust='grad', fin='grad', ht='grad', wing='grad', wingf='grad', wingt='grad', belly='grad',
         nac='grad', nacf='grad', nact='grad', pylon='#2A4537', plug='#2A4537', fan='#18281F', hub='#A9D6BE', tyre='#18281F', strut='#A9D6BE', gstroke='#A9D6BE', sw=1,
         detail='#A9D6BE99', glass='#A9D6BE55', dot='#F2C14E', dotring='#1F3329'),
  g=lambda u:[lin(u+k,[(0,'#A9D6BE30'),(1,'#A9D6BE08')]) for k in ['fus','fin','ht','wing','wingf','belly','nac','fust','wingt','nact']]+[rad(u+'fusf',[(0,'#A9D6BE30'),(1,'#A9D6BE08')]),rad(u+'nacf',[(0,'#A9D6BE30'),(1,'#A9D6BE08')])]),
 dict(name='4 · Two-tone', note='Cream airframe, terracotta engines, green tail: parts easy to tell apart', bg='#FFFDF8', fg='#1F2A24', sub='#5E6B63',
  sw=1.3, details=True, hilite='#FFFFFF', shadow='#B9B2A3', ground='#E2DCCF', dotr=6,
  c=dict(stroke='#2F5D4A', fus='grad', fusf='grad', fust='grad', fin='grad', ht='grad', wing='grad', wingf='grad', wingt='grad', belly='grad',
         nac='grad', nacf='grad', nact='grad', pylon='#D9C9B3', plug='#7A3A20', fan='grad', hub='#F4F1EA', tyre='#1F2A24', strut='#5E6B63',
         detail='#2F5D4A88', glass='#2F5D4A', dot='#1F2A24', dotring='#8CC4A6'),
  g=lambda u:[lin(u+'fus',body('#FFFDF8','#F4F1EA','#E6DFD0','#CFC5B1')), rad(u+'fusf',[(0,'#FFFDF8'),(0.65,'#EDE7DA'),(1,'#CFC5B1')]),
    lin(u+'fust',[(0,'#E2DACA'),(0.5,'#FFFDF8'),(1,'#E2DACA')]), lin(u+'fin',[(0,'#3E7A60'),(1,'#24493A')]),lin(u+'ht',[(0,'#3E7A60'),(1,'#24493A')]),
    lin(u+'wing',[(0,'#EFE9DC'),(1,'#CFC5B1')]),lin(u+'wingf',[(0,'#EFE9DC'),(1,'#C9BEA8')]),lin(u+'wingt',[(0,'#E2DACA'),(1,'#F7F3EA')],False),
    lin(u+'belly',[(0,'#E6DFD0'),(1,'#C4B9A3')]),lin(u+'nac',body('#F0A47F','#E07B52','#B4552F','#7E3519')),rad(u+'nacf',[(0,'#F3B492'),(0.7,'#D06A41'),(1,'#8C3C1C')]),
    lin(u+'nact',[(0,'#B4552F'),(0.5,'#EE9A73'),(1,'#B4552F')]), rad(u+'fan',[(0,'#5A3324'),(1,'#22140E')],.5,.5)]),
 dict(name='5 · Night glow', note='Dark airframe lit by a mint rim light; dots pop on the dark theme', bg='#131A16', fg='#EFEADF', sub='#A4AE9F',
  sw=1.6, details=True, hilite='#8CC4A6', ground='#2C3A32', dotr=6, glow=True,
  c=dict(stroke='url(#RIM)', fus='grad', fusf='grad', fust='grad', fin='grad', ht='grad', wing='grad', wingf='grad', wingt='grad', belly='grad',
         nac='grad', nacf='grad', nact='grad', pylon='#1A241F', plug='#0E1411', fan='#070A08', hub='#8CC4A6', tyre='#050806', strut='#4B584F',
         detail='#8CC4A666', glass='#8CC4A6AA', dot='#8CC4A6', dotring='#131A16'),
  g=lambda u:[lin(u+k,[(0,'#2A3A31'),(0.5,'#18221D'),(1,'#0C110E')]) for k in ['fus','fin','ht','wing','wingf','belly','nac']]+
    [lin(u+k,[(0,'#131A16'),(0.5,'#26362D'),(1,'#131A16')]) for k in ['fust','nact']]+[lin(u+'wingt',[(0,'#1E2A23'),(1,'#151D19')],False),
     rad(u+'fusf',[(0,'#2E4036'),(1,'#0C110E')]),rad(u+'nacf',[(0,'#2E4036'),(1,'#0C110E')])]),
 dict(name='6 · Wireframe', note='Lines only, with centre lines and a 2 m ruler', bg='#1B241F', fg='#EFEADF', sub='#A4AE9F',
  sw=1.2, details=True, ground='#8CC4A666', dotr=6, construct='#8CC4A666',
  c=dict(stroke='#8CC4A6', fus='none', fusf='none', fust='none', fin='none', ht='none', wing='none', wingf='none', wingt='none', belly='none',
         nac='none', nacf='none', nact='none', pylon='none', plug='none', fan='none', hub='none', tyre='none', strut='none', gstroke='#8CC4A6', sw=1.2,
         detail='#8CC4A688', glass='none', dot='#E07B52', dotring='#1B241F'),
  g=lambda u:[]),
]

def card(st, g, pts, u):
    (sd,sw_,sh),(fd,fw,fh),(td,tw,th),_=views(g,st,pts,u)
    W=max(sw_, fw+tw+30)+48; H=70+sh+30+max(fh,th)+40
    defs=''.join(st['g'](u))+f'<filter id="{u}blur" x="-10%" y="-200%" width="120%" height="500%"><feGaussianBlur stdDeviation="4"/></filter>'
    if st.get('glow'):
        defs+=f'<filter id="{u}glow"><feGaussianBlur stdDeviation="2.4" result="b"/><feMerge><feMergeNode in="b"/><feMergeNode in="SourceGraphic"/></feMerge></filter>'
        defs+='<linearGradient id="RIM" x1="0" y1="0" x2="0" y2="1"><stop offset="0" stop-color="#B8E6CC"/><stop offset=".5" stop-color="#8CC4A6"/><stop offset="1" stop-color="#2F5D4A"/></linearGradient>'
    filt=f'filter="url(#{u}glow)"' if st.get('glow') else ''
    o=f'<rect width="{W}" height="{H}" rx="18" fill="{st["bg"]}"/>'
    o+=f'<text x="24" y="40" font-family="DejaVu Sans" font-size="22" font-weight="700" fill="{st["fg"]}">{st["name"]}</text>'
    o+=f'<text x="24" y="62" font-family="DejaVu Sans" font-size="14" fill="{st["sub"]}">{st["note"]}</text>'
    o+=f'<g transform="translate(24,80)" {filt}>{sd}</g>'
    y2=80+sh+30
    o+=f'<g transform="translate(24,{y2})" {filt}>{fd}</g><g transform="translate({24+fw+30},{y2})" {filt}>{td}</g>'
    lab=lambda x,y,t: f'<text x="{x}" y="{y}" font-family="DejaVu Sans" font-size="12" fill="{st["sub"]}" letter-spacing="1">{t}</text>'
    o+=lab(24,y2-8,'HEAD-ON')+lab(24+fw+30,y2-8,'TOP')+lab(W-90,78,'SIDE')
    return f'<svg xmlns="http://www.w3.org/2000/svg" width="{W}" height="{H}"><defs>{defs}</defs>{o}</svg>', W, H

if __name__=='__main__':
    g=airbus('A320'); pts=points_for('fenix-a320-cfm-sharklets')
    cards=[card(st,g,pts,f's{i}') for i,st in enumerate(STYLES)]
    cw=max(c[1] for c in cards); ch=max(c[2] for c in cards); gap=28
    W=2*cw+3*gap; H=3*ch+4*gap+70
    o=f'<svg xmlns="http://www.w3.org/2000/svg" width="{W}" height="{H}"><rect width="100%" height="100%" fill="#E9E5DC"/>'
    o+=f'<text x="{gap}" y="52" font-family="DejaVu Sans" font-size="30" font-weight="700" fill="#1F2A24">A320 with sharklets · profile-editor drawing styles</text>'
    for i,(svg,w,h) in enumerate(cards):
        x=gap+(i%2)*(cw+gap); y=70+gap+(i//2)*(ch+gap)
        inner=svg.split('>',1)[1].rsplit('</svg>',1)[0]
        o+=f'<g transform="translate({x},{y})">{inner}</g>'
        open(f'/tmp/acd/style_{i+1}.svg','w').write(svg)
    o+='</svg>'
    open('/tmp/acd/styles.svg','w').write(o)
    subprocess.run(['rsvg-convert','/tmp/acd/styles.svg','-o','/tmp/acd/styles.png'],check=True)
    print(W,H)
