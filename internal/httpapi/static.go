package httpapi

import "net/http"

// indexHTML 内嵌的研究者复核页面：展示批次、候选拼接边（碎片关系图）与假设证据侧栏。
const indexHTML = `<!DOCTYPE html>
<html lang="zh">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>考古陶片拼接假设证据台</title>
<style>
  :root { --line:#e3e6ea; --muted:#8a94a0; --accent:#3b6ea5; --ok:#2f9e6f; --bad:#c0392b; }
  * { box-sizing:border-box; }
  body { margin:0; font-family:system-ui,-apple-system,"PingFang SC",sans-serif; color:#222; background:#f7f8fa; }
  header { padding:14px 24px; background:#fff; border-bottom:1px solid var(--line); }
  header h1 { font-size:18px; margin:0; }
  header p { margin:4px 0 0; color:var(--muted); font-size:13px; }
  main { display:grid; grid-template-columns:1fr 340px; gap:16px; padding:16px 24px; max-width:1200px; margin:0 auto; }
  .panel { background:#fff; border:1px solid var(--line); border-radius:8px; padding:16px; }
  .panel h2 { font-size:14px; margin:0 0 12px; color:#333; }
  table { width:100%; border-collapse:collapse; font-size:13px; }
  th,td { text-align:left; padding:6px 8px; border-bottom:1px solid var(--line); }
  th { color:var(--muted); font-weight:600; }
  .tag { display:inline-block; padding:1px 8px; border-radius:10px; font-size:11px; background:#eef2f6; color:#556; }
  .tag.ok { background:#e6f5ee; color:var(--ok); }
  .tag.bad { background:#fdecea; color:var(--bad); }
  .bar { height:6px; border-radius:3px; background:#eceff3; overflow:hidden; }
  .bar > i { display:block; height:100%; background:var(--accent); }
  .empty { color:var(--muted); font-size:13px; }
  button { border:1px solid var(--line); background:#fff; border-radius:6px; padding:6px 12px; font-size:13px; cursor:pointer; }
  button:hover { border-color:var(--accent); color:var(--accent); }
  ul { margin:0; padding-left:18px; font-size:13px; }
  li { margin:4px 0; }
  @media (max-width:860px){ main { grid-template-columns:1fr; } }
</style>
</head>
<body>
<header>
  <h1>考古陶片拼接假设证据台</h1>
  <p>记录陶片特征 · 计算候选拼接边 · 追踪假设证据与否决理由</p>
</header>
<main>
  <section class="panel">
    <h2>发掘批次</h2>
    <div id="batches" class="empty">加载中…</div>
    <h2 style="margin-top:20px">候选拼接边（碎片关系图）</h2>
    <div id="edges" class="empty">选择批次后展示候选边</div>
    <h2 style="margin-top:20px">拼接假设</h2>
    <div id="hypotheses" class="empty">—</div>
  </section>
  <aside class="panel">
    <h2>证据侧栏</h2>
    <div id="evidence" class="empty">点击假设查看证据</div>
    <h2 style="margin-top:20px">系统状态</h2>
    <div id="stats" class="empty">加载中…</div>
  </aside>
</main>
<script>
const api = async (p) => (await fetch('/api'+p)).json();
async function renderBatches(){
  const d = await api('/batches');
  const el = document.getElementById('batches');
  if(!d.data || !d.data.length){ el.textContent = '暂无批次'; return; }
  el.innerHTML = '<table><tr><th>名称</th><th>遗址</th><th>状态</th><th>版本</th></tr>' +
    d.data.map(b => '<tr><td>'+b.name+'</td><td>'+b.site+'</td><td><span class="tag">'+b.status+'</span></td><td>'+b.version+'</td></tr>').join('') +
    '</table>';
}
async function renderEdges(){
  const batches = (await api('/batches')).data || [];
  if(!batches.length) return;
  const b = batches[0];
  const d = await api('/batches/'+b.id+'/matches');
  const el = document.getElementById('edges');
  const list = d.data || [];
  if(!list.length){ el.textContent = '暂无候选边（先计算匹配）'; return; }
  el.innerHTML = '<table><tr><th>陶片 A</th><th>陶片 B</th><th>得分</th><th></th></tr>' +
    list.slice(0,20).map(e => '<tr><td>'+short(e.sherd_a)+'</td><td>'+short(e.sherd_b)+'</td><td>'+
      '<div class="bar"><i style="width:'+Math.round(e.score*100)+'%"></i></div>'+e.score.toFixed(2)+'</td>'+
      '<td><span class="tag">'+'边缘'+e.edge_compat.toFixed(2)+'</span></td></tr>').join('') + '</table>';
}
async function renderHypotheses(){
  const batches = (await api('/batches')).data || [];
  if(!batches.length) return;
  const b = batches[0];
  const d = await api('/batches/'+b.id+'/hypotheses');
  const el = document.getElementById('hypotheses');
  const list = d.data || [];
  if(!list.length){ el.textContent = '暂无假设'; return; }
  el.innerHTML = '<table><tr><th>名称</th><th>状态</th><th>成员</th><th></th></tr>' +
    list.map(h => '<tr><td>'+h.name+'</td><td><span class="tag '+(h.status==='confirmed'?'ok':(h.status==='rejected'?'bad':''))+'">'+h.status+'</span></td>'+
      '<td>'+h.members.map(short).join(', ')+'</td>'+
      '<td><button onclick="showEvidence(\''+h.id+'\')">证据</button></td></tr>').join('') + '</table>';
}
async function showEvidence(id){
  const d = await api('/hypotheses/'+id+'/evidence');
  const el = document.getElementById('evidence');
  const list = d.data || [];
  if(!list.length){ el.textContent = '（暂无证据）'; return; }
  el.innerHTML = '<ul>'+list.map(e => '<li><b>'+(e.supports?'支持':'否决')+'</b> ['+e.kind+'] '+e.description+'</li>').join('')+'</ul>';
}
async function renderStats(){
  const d = await api('/stats');
  const s = d.data || {};
  const el = document.getElementById('stats');
  el.innerHTML = '<table><tr><td>批次</td><td>'+s.batches+'</td></tr>'+
    '<tr><td>陶片</td><td>'+s.sherds+'</td></tr>'+
    '<tr><td>候选边</td><td>'+s.candidate_edges+'</td></tr>'+
    '<tr><td>假设</td><td>'+s.hypotheses+'</td></tr>'+
    '<tr><td>已确认</td><td>'+s.confirmed_hypotheses+'</td></tr>'+
    '<tr><td>冲突</td><td>'+s.conflicts+'</td></tr>'+
    '<tr><td>研究版本</td><td>'+s.research_versions+'</td></tr></table>';
}
const short = (s) => s ? s.slice(0,8) : '';
async function refresh(){ await Promise.all([renderBatches(),renderEdges(),renderHypotheses(),renderStats()]); }
refresh();
</script>
</body>
</html>`

func (s *Server) handleIndex(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_, _ = w.Write([]byte(indexHTML))
}

func (s *Server) handleStatic(w http.ResponseWriter, r *http.Request) {
	http.NotFound(w, r)
}
