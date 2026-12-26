// Prints build/guide.html to build/guide.pdf, and lists labels in the figures that
// overlap or do not fit.
const {chromium}=require('playwright');(async()=>{const b=await chromium.launch();const p=await b.newPage({viewport:{width:658,height:1000}});
await p.goto('file://'+__dirname+'/build/guide.html');await p.evaluate(()=>document.fonts.ready);
const bad=await p.evaluate(()=>{const out=[];
// The box of a label in the coordinates of its figure, also inside a shifted group.
const box=t=>{const b=t.getBBox(),m=t.ownerSVGElement.getCTM().inverse().multiply(t.getCTM());return {x:b.x*m.a+m.e,y:b.y*m.d+m.f,width:b.width*m.a,height:b.height*m.d}};
document.querySelectorAll('svg').forEach((s,i)=>{const v=s.viewBox.baseVal;const T=[...s.querySelectorAll('text')].filter(t=>t.textContent).map(t=>({t:t.textContent,b:box(t)}));const R=[...s.querySelectorAll('rect')].map(box);
T.forEach((a,k)=>{const A=a.b;if(A.x<0||A.y<0||A.x+A.width>v.width||A.y+A.height>v.height)out.push(`fig${i+1} outside: ${a.t}`);
R.forEach(r=>{const cx=A.x+A.width/2,cy=A.y+A.height/2;if(cx>r.x&&cx<r.x+r.width&&cy>r.y&&cy<r.y+r.height&&r.height<120&&(A.x<r.x+2||A.x+A.width>r.x+r.width-2))out.push(`fig${i+1} wider than box: ${a.t} ${Math.round(A.width)}>${r.width}`)});
T.slice(k+1).forEach(c=>{const B=c.b;const ox=Math.min(A.x+A.width,B.x+B.width)-Math.max(A.x,B.x),oy=Math.min(A.y+A.height,B.y+B.height)-Math.max(A.y,B.y);if(ox>1&&oy>3)out.push(`fig${i+1} overlap: ${a.t} / ${c.t}`)})})});return out});
console.log(bad.join('\n')||'figures ok');
await p.pdf({path:__dirname+'/build/guide.pdf',preferCSSPageSize:true,printBackground:true,outline:true,tagged:true,displayHeaderFooter:true,headerTemplate:'<span></span>',footerTemplate:'<div style="width:100%;font:8px Inter;color:#5A6673;padding:0 18mm;display:flex;justify-content:space-between"><span>Clean architecture in Go</span><span class="pageNumber"></span></div>'});await b.close()})()
