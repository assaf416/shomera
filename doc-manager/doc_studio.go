package main

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// GET /doc-studio — management UI for the v2 documents. Lists every document type,
// builds a form from its field spec, and previews/downloads the PDF.
func docStudioPage(c *gin.Context) {
	c.Data(http.StatusOK, "text/html; charset=utf-8", []byte(docStudioHTML))
}

const docStudioHTML = `<!DOCTYPE html>
<html dir="rtl" lang="he"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1">
<title>Doc Studio — ניהול מסמכים</title>
<style>
 :root{--blue:#018ccf;--navy:#0e2a63;--line:#e2e8f0;--muted:#64748b;--bg:#f4f6fb;}
 *{box-sizing:border-box;} body{margin:0;font-family:'Assistant','Segoe UI',Arial,sans-serif;background:var(--bg);color:#1e293b;}
 .top{background:linear-gradient(135deg,var(--navy),#0a1f4d);color:#fff;padding:14px 20px;display:flex;align-items:center;gap:10px;}
 .top h1{margin:0;font-size:1.2rem;} .top .sub{opacity:.8;font-size:.82rem;}
 .wrap{display:grid;grid-template-columns:230px 1fr;gap:16px;padding:16px;max-width:1200px;margin:0 auto;}
 @media(max-width:760px){.wrap{grid-template-columns:1fr;}}
 .list{background:#fff;border:1px solid var(--line);border-radius:12px;overflow:hidden;height:max-content;}
 .list a{display:flex;align-items:center;gap:8px;padding:11px 14px;border-bottom:1px solid var(--line);cursor:pointer;font-weight:700;font-size:.9rem;color:#1e293b;text-decoration:none;}
 .list a:hover{background:#f7f9fd;} .list a.on{background:var(--blue);color:#fff;}
 .panel{background:#fff;border:1px solid var(--line);border-radius:12px;padding:18px;}
 .panel h2{margin:.1rem 0 .3rem;color:var(--navy);} .panel .ep{color:var(--muted);font-size:.8rem;direction:ltr;text-align:right;}
 fieldset{border:1px solid var(--line);border-radius:10px;margin:12px 0;padding:10px 14px;}
 legend{font-weight:800;color:var(--navy);padding:0 6px;font-size:.9rem;}
 .grid{display:grid;grid-template-columns:1fr 1fr;gap:8px 14px;}
 @media(max-width:620px){.grid{grid-template-columns:1fr;}}
 .fld label{display:block;font-size:.74rem;color:var(--muted);margin-bottom:2px;}
 .fld input,.fld select{width:100%;border:1px solid var(--line);border-radius:7px;padding:.4rem .55rem;font-family:inherit;font-size:.86rem;}
 .yn{display:grid;grid-template-columns:1fr 1fr 1fr;gap:6px 12px;}
 @media(max-width:620px){.yn{grid-template-columns:1fr;}}
 .yn .fld select{padding:.3rem;}
 .bar{display:flex;gap:8px;flex-wrap:wrap;margin-top:14px;position:sticky;bottom:0;background:#fff;padding-top:8px;}
 .btn{border:1px solid var(--line);background:#fff;border-radius:9px;padding:.55rem 1rem;font-weight:800;font-size:.86rem;cursor:pointer;font-family:inherit;}
 .btn.pri{background:var(--blue);color:#fff;border-color:var(--blue);} .btn.nv{background:var(--navy);color:#fff;border-color:var(--navy);}
 iframe{width:100%;height:70vh;border:1px solid var(--line);border-radius:10px;margin-top:12px;background:#fff;}
 .empty{color:var(--muted);text-align:center;padding:50px 10px;}
</style></head><body>
<div class="top"><span style="font-size:1.4rem;">🗂️</span><div><h1>Doc Studio</h1><div class="sub">ניהול, תצוגה והורדה של כל סוגי המסמכים · API v2</div></div></div>
<div class="wrap">
  <nav class="list" id="list"></nav>
  <main class="panel"><div id="body" class="empty">בחר סוג מסמך מהרשימה…</div></main>
</div>
<script>
var TYPES=[], CUR=null;
function el(t,a,h){var e=document.createElement(t);if(a)for(var k in a)e.setAttribute(k,a[k]);if(h!=null)e.innerHTML=h;return e;}
fetch('/api/v2/documents').then(function(r){return r.json();}).then(function(d){
  TYPES=d.documents; var list=document.getElementById('list');
  TYPES.forEach(function(t){ var a=el('a',{'data-k':t.key},'<i class="bi"></i>'+t.name); a.onclick=function(){select(t.key);}; list.appendChild(a); });
});
function field(f,val){ var box=el('div',{'class':'fld'}); box.appendChild(el('label',null,f.label+' <span style="opacity:.5">('+f.key+')</span>'));
  box.appendChild(el('input',{name:f.key,value:val||''})); return box; }
function ynField(f){ var box=el('div',{'class':'fld'}); box.appendChild(el('label',null,f.label));
  box.appendChild(el('select',{name:f.key}, '<option value=""></option><option value="no">לא</option><option value="yes">כן</option>')); return box; }
function select(key){
  CUR=TYPES.filter(function(t){return t.key===key;})[0];
  document.querySelectorAll('#list a').forEach(function(a){a.classList.toggle('on',a.getAttribute('data-k')===key);});
  var b=document.getElementById('body'); b.className=''; b.innerHTML='';
  b.appendChild(el('h2',null,CUR.name));
  b.appendChild(el('div',{'class':'ep'},'POST /api/v2/documents/'+CUR.key+'/{preview,pdf}'));
  var form=el('form',{id:'f'});
  (CUR.sections||[]).forEach(function(s){
    var fs=el('fieldset'); fs.appendChild(el('legend',null,s.title)); var g=el('div',{'class':'grid'});
    s.fields.forEach(function(f){ g.appendChild(field(f)); }); fs.appendChild(g); form.appendChild(fs);
  });
  if(CUR.yesno && CUR.yesno.length){
    var fs=el('fieldset'); fs.appendChild(el('legend',null,'שאלון כן/לא')); var g=el('div',{'class':'yn'});
    CUR.yesno.forEach(function(f){ g.appendChild(ynField(f)); }); fs.appendChild(g); form.appendChild(fs);
  }
  b.appendChild(form);
  var bar=el('div',{'class':'bar'});
  bar.appendChild(btn('👁️ תצוגה מקדימה','pri',preview));
  bar.appendChild(btn('📄 פתח PDF','nv',function(){pdf(true);}));
  bar.appendChild(btn('⬇️ הורד PDF','',function(){pdf(false);}));
  b.appendChild(bar);
  b.appendChild(el('div',{id:'out'}));
}
function btn(t,c,fn){var e=el('button',{'class':'btn '+(c||''),type:'button'},t);e.onclick=fn;return e;}
function collect(){ var o={}; new FormData(document.getElementById('f')).forEach(function(v,k){ if(v!=='')o[k]=v; }); return o; }
function preview(){
  fetch('/api/v2/documents/'+CUR.key+'/preview',{method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify(collect())})
    .then(function(r){return r.text();}).then(function(html){
      var out=document.getElementById('out'); out.innerHTML=''; var f=el('iframe'); out.appendChild(f);
      f.contentDocument.open(); f.contentDocument.write(html); f.contentDocument.close();
    });
}
function pdf(inline){
  fetch('/api/v2/documents/'+CUR.key+'/pdf'+(inline?'?inline=1':''),{method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify(collect())})
    .then(function(r){return r.blob();}).then(function(blob){
      var url=URL.createObjectURL(blob);
      if(inline){ window.open(url,'_blank'); }
      else{ var a=el('a',{href:url,download:CUR.key+'.pdf'}); document.body.appendChild(a); a.click(); a.remove(); }
    });
}
</script></body></html>`
