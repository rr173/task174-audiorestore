// Package webui 提供轻量 HTML 复核页面，数据来自后端 API。
package webui

import "html/template"

// Page 是页面渲染上下文。
type Page struct {
	Title string
	APIBase string
}

// IndexHTML 是复核台首页模板：资产列表、区段时间线、候选对比入口。
var IndexHTML = template.Must(template.New("index").Parse(`<!DOCTYPE html>
<html lang="zh-CN">
<head>
<meta charset="utf-8">
<title>{{.Title}}</title>
<style>
body{font-family:-apple-system,BlinkMacSystemFont,"Segoe UI",sans-serif;margin:2rem;color:#222;background:#fafafa}
h1{font-size:1.4rem}table{border-collapse:collapse;width:100%;margin-top:1rem;background:#fff}
th,td{border:1px solid #ddd;padding:.5rem .75rem;text-align:left;font-size:.85rem}
th{background:#f0f0f0}code{background:#eee;padding:.1rem .3rem;border-radius:4px}
.card{background:#fff;border:1px solid #e0e0e0;border-radius:8px;padding:1rem;margin-bottom:1rem}
.badge{display:inline-block;padding:.15rem .5rem;border-radius:999px;font-size:.75rem;background:#e8f0fe;color:#1a56db}
</style>
</head>
<body>
<h1>🎧 {{.Title}}</h1>
<div class="card">
<p>数据均来自后端实际计算结果。查看资产与区段时请访问 <code>{{.APIBase}}/assets</code>。</p>
<p>核心状态机：<span class="badge">资产</span> 待分析 → 可复核 → 修复中 → 已交付 → 已封存；
<span class="badge">候选</span> 待评估 → 可用 → 被批准 / 被拒绝 / 超出掩码；
<span class="badge">方案</span> 草案 → 待签核 → 已交付 → 修订中。</p>
</div>
<script>
async function loadOverview(){
  try{
    const r = await fetch('{{.APIBase}}/overview');
    const o = await r.json();
    document.getElementById('stats').innerHTML =
      '资产 ' + o.asset_count + ' ｜ 区段 ' + o.segment_count +
      ' ｜ 瑕疵 ' + o.flaw_count + ' ｜ 候选 ' + o.candidate_count +
      ' ｜ 已批准 ' + o.approved_count + ' ｜ 方案 ' + o.plan_count +
      ' ｜ 已交付 ' + o.delivered_plan_count;
  }catch(e){ document.getElementById('stats').textContent = '加载失败：' + e; }
}
loadOverview();
</script>
<p id="stats" class="badge" style="font-size:.9rem">加载统计中…</p>
</body>
</html>
`))
