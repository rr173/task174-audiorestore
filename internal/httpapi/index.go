package httpapi

import (
	"net/http"

	"task174-audiorestore/internal/webui"
)

// handleIndex 渲染复核台首页。
func (a *API) handleIndex(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}
	webui.RenderIndex(w, "/api")
}
