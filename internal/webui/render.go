package webui

import "net/http"

// RenderIndex 渲染首页 HTML。
func RenderIndex(w http.ResponseWriter, apiBase string) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_ = IndexHTML.Execute(w, Page{Title: "数字音频母带修复决策复核台", APIBase: apiBase})
}
