"""Helpers that draw the figures as SVG."""
from html import escape as e
C={'domain':('#FFE7B8','#8A5300'),'usecase':('#D6E6FF','#1B4F9C'),'adapter':('#D3F0E0','#11694A'),
   'controller':('#EBDDFB','#6A35A8'),'cmd':('#E6E9ED','#46505C'),'ext':('#FFFFFF','#46505C'),'bad':('#FFE0DC','#B3261E')}
INK='#1D2630'; MUTE='#5A6673'; RED='#B3261E'; GREEN='#11694A'
_n=[0]
def svg(w,h,body,label):
    _n[0]+=1; i=_n[0]
    defs=''.join(f'<marker id="a{i}{k}" viewBox="0 0 10 10" refX="9" refY="5" markerWidth="7" markerHeight="7" orient="auto-start-reverse"><path d="M0 0L10 5L0 10z" fill="{c}"/></marker>' for k,c in (('k',INK),('r',RED),('g',GREEN)))
    return f'<svg viewBox="0 0 {w} {h}" width="{w}" height="{h}" role="img" aria-label="{e(label)}"><defs>{defs}</defs>{body.replace("@@",str(i))}</svg>'
def text(x,y,s,size=12,fill=INK,anchor='middle',weight=400,mono=False,halo=False):
    st='paint-order:stroke;stroke:#fff;stroke-width:5px;stroke-linejoin:round;' if halo else ''
    f="font-family:'JetBrains Mono';" if mono else ''
    return f'<text x="{x}" y="{y}" font-size="{size}" fill="{fill}" text-anchor="{anchor}" font-weight="{weight}" style="{st}{f}">{e(s)}</text>'
def box(x,y,w,h,title,layer,sub=(),mono=True,size=12,dash=False,top=False):
    bg,fg=C[layer]; o=f'<rect x="{x}" y="{y}" width="{w}" height="{h}" rx="5" fill="{bg}" stroke="{fg}" stroke-width="1.2"{" stroke-dasharray=\"5 4\"" if dash else ""}/>'
    sub=[sub] if isinstance(sub,str) else list(sub)
    sub=[s for s in sub if s] if len(sub)==1 else sub
    lh=15; tot=lh*(1+len(sub)); y0=(y+19 if top else y+(h-tot)/2+11.5)
    o+=text(x+w/2,y0,title,size,fg,weight=600,mono=mono)
    for k,s in enumerate(sub): o+=text(x+w/2,y0+lh*(k+1),s,11,INK)
    return o
def line(x1,y1,x2,y2,c='k',dash=False,head=True,w=1.4):
    col={'k':INK,'r':RED,'g':GREEN}[c]
    return f'<line x1="{x1}" y1="{y1}" x2="{x2}" y2="{y2}" stroke="{col}" stroke-width="{w}"{" stroke-dasharray=\"5 4\"" if dash else ""}{f" marker-end=\"url(#a@@{c})\"" if head else ""}/>'
def path(d,c='k',dash=False):
    col={'k':INK,'r':RED,'g':GREEN}[c]
    return f'<path d="{d}" fill="none" stroke="{col}" stroke-width="1.4"{" stroke-dasharray=\"5 4\"" if dash else ""} marker-end="url(#a@@{c})"/>'
def cross(x,y,r=7): return f'<path d="M{x-r} {y-r}L{x+r} {y+r}M{x+r} {y-r}L{x-r} {y+r}" stroke="{RED}" stroke-width="3" stroke-linecap="round"/>'
def seq(lanes,steps,label,step=30,w=660):
    """lanes: (x,title,sub,layer,width). steps: ('msg',i,j,text[,ret]) ('self',i,text[,layer]) ('open',i,j,text) ('close',)"""
    y=54; o=''; back=''; st=[]
    for s in steps:
        if s[0]=='msg':
            y+=step; a,b=lanes[s[1]][0],lanes[s[2]][0]; ret=len(s)>4 and s[4]; d=1 if b>a else -1
            o+=line(a+d*5,y,b-d*5,y,dash=bool(ret))+text((a+b)/2,y-6,s[3],11.5,halo=True)
        elif s[0]=='self':
            y+=step+2; x=lanes[s[1]][0]; bg,fg=C[lanes[s[1]][3]] if len(s)<4 else C[s[3]]
            tw=len(s[2])*6.0+16; x0=min(max(x-tw/2,2),w-tw-2)
            o+=f'<rect x="{x0}" y="{y-17}" width="{tw}" height="22" rx="4" fill="{bg}" stroke="{fg}"/>'+text(x0+tw/2,y-2,s[2],11.5)
        elif s[0]=='open': y+=16; st.append((s,y)); y+=8
        elif s[0]=='close':
            s0,y0=st.pop(); y+=14; a=lanes[s0[1]][0]-26; b=lanes[s0[2]][0]+40
            back+=f'<rect x="{a}" y="{y0}" width="{b-a}" height="{y-y0}" rx="5" fill="#F1F5FA" stroke="#8FA3BA" stroke-dasharray="4 3"/>'
            o+=text(a+7,y0+14,s0[3],11,MUTE,'start',600)
    H=y+18; life=''.join(f'<line x1="{l[0]}" y1="50" x2="{l[0]}" y2="{H-6}" stroke="#B4BDC8" stroke-width="1.2"/>' for l in lanes)
    heads=''.join(box(l[0]-l[4]/2,6,l[4],44,l[1],l[3],l[2],size=11.5) for l in lanes)
    return svg(w,H,back+life+heads+o,label)
