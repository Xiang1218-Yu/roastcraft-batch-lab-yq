package http

import (
	"net/http"
	"strings"

	"roastcraft-batch-lab-yq/api"
)

func (h *Handlers) Profiles(writer http.ResponseWriter, request *http.Request) {
	if MatchMethod(request, http.MethodGet) {
		switch request.URL.Query().Get("view") {
		case "family":
			Write(writer, http.StatusOK, h.Profile.CompareFamily(request.URL.Query().Get("q"), request.URL.Query().Get("roast_level")))
			return
		case "versions":
			Write(writer, http.StatusOK, h.Profile.VersionDigest(request.URL.Query().Get("q")))
			return
		}
		Write(writer, http.StatusOK, h.Profile.List(request.URL.Query().Get("q")))
		return
	}
	if !MatchMethod(request, http.MethodPost) {
		writer.WriteHeader(http.StatusMethodNotAllowed)
		return
	}
	var input api.ProfileRequest
	if err := Decode(request, &input); err != nil {
		Error(writer, err)
		return
	}
	profile, err := h.Profile.Create(input.Name, input.RoastLevel, actor(input.Actor), input.Points, input.TargetLoss, input.ParentID)
	if err != nil {
		Error(writer, err)
		return
	}
	Write(writer, http.StatusCreated, profile)
}

func (h *Handlers) CompareProfiles(writer http.ResponseWriter, request *http.Request) {
	left, right := request.URL.Query().Get("left"), request.URL.Query().Get("right")
	comparison, err := h.Profile.CompareProfiles(left, right)
	if err != nil {
		Error(writer, err)
		return
	}
	Write(writer, http.StatusOK, comparison)
}

func (h *Handlers) ProfileResource(writer http.ResponseWriter, request *http.Request) {
	parts := strings.Split(strings.Trim(strings.TrimPrefix(request.URL.Path, "/v1/profiles/"), "/"), "/")
	if len(parts) != 2 || !MatchMethod(request, http.MethodPost) {
		writer.WriteHeader(http.StatusNotFound)
		return
	}
	if parts[1] == "explain" {
		value, err := h.Profile.Explain(parts[0])
		if err != nil {
			Error(writer, err)
			return
		}
		Write(writer, http.StatusOK, value)
		return
	}
	if parts[1] == "retire" {
		profile, err := h.Profile.RetirementPlan(parts[0], actor(request.Header.Get("X-Actor")))
		if err != nil {
			Error(writer, err)
			return
		}
		Write(writer, http.StatusOK, profile)
		return
	}
	if parts[1] != "publish" {
		writer.WriteHeader(http.StatusNotFound)
		return
	}
	profile, err := h.Profile.Publish(parts[0], actor(request.Header.Get("X-Actor")))
	if err != nil {
		Error(writer, err)
		return
	}
	Write(writer, http.StatusOK, profile)
}
