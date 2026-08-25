package http

import "net/http"

func (h *Handlers) Workspace(writer http.ResponseWriter, request *http.Request) {
	if !MatchMethod(request, http.MethodGet) {
		writer.WriteHeader(http.StatusMethodNotAllowed)
		return
	}
	value := h.WorkspaceSvc.Dashboard()
	value["notifications"] = h.WorkspaceSvc.NotificationsList()
	value["actions"] = h.WorkspaceSvc.Actions()
	Write(writer, http.StatusOK, value)
}

func (h *Handlers) Export(writer http.ResponseWriter, request *http.Request) {
	if !MatchMethod(request, http.MethodGet) {
		writer.WriteHeader(http.StatusMethodNotAllowed)
		return
	}
	if request.URL.Query().Get("format") == "csv" {
		batchID := request.URL.Query().Get("batch_id")
		writer.Header().Set("Content-Type", "text/csv; charset=utf-8")
		writer.WriteHeader(http.StatusOK)
		_, _ = writer.Write([]byte(h.Exporter.CSV(batchID)))
		return
	}
	data, err := h.Exporter.JSON()
	if err != nil {
		Error(writer, err)
		return
	}
	writer.Header().Set("Content-Type", "application/json")
	writer.WriteHeader(http.StatusOK)
	_, _ = writer.Write(data)
}
