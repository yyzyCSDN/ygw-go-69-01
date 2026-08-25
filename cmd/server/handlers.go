package main

import (
	"encoding/json"
	"net/http"
	"strconv"

	"yardcrane/internal/yard"
)

type registerRequest struct {
	Container string `json:"container"`
	Bay       string `json:"bay"`
	Slot      string `json:"slot"`
}

type relocateRequest struct {
	Moves []yard.BayMove `json:"moves"`
}

type writebackRequest struct {
	Containers []string `json:"containers"`
}

type moveRequest struct {
	Crane string `json:"crane"`
	Bay   string `json:"bay"`
	Coord int    `json:"coord"`
}

type takeoverRequest struct {
	Crane    string `json:"crane"`
	Operator string `json:"operator"`
}

type calibrateRequest struct {
	Crane string `json:"crane"`
	Coord int    `json:"coord"`
}

type handoverCompleteRequest struct {
	Crane string `json:"crane"`
	Bay   string `json:"bay"`
}

type dispatchRequest struct {
	TaskID string `json:"task_id"`
}

type completeRequest struct {
	TaskID string `json:"task_id"`
}

func writeJSON(writer http.ResponseWriter, status int, value any) {
	writer.Header().Set("Content-Type", "application/json")
	writer.WriteHeader(status)
	_ = json.NewEncoder(writer).Encode(value)
}

func writeError(writer http.ResponseWriter, status int, message string) {
	writeJSON(writer, status, map[string]string{"error": message})
}

func decodeJSON(writer http.ResponseWriter, request *http.Request, target any) bool {
	if err := json.NewDecoder(request.Body).Decode(target); err != nil {
		writeError(writer, http.StatusBadRequest, "invalid json body: "+err.Error())
		return false
	}
	return true
}

func (s *Server) registerTaskHandler() http.HandlerFunc {
	return func(writer http.ResponseWriter, request *http.Request) {
		var payload registerRequest
		if !decodeJSON(writer, request, &payload) {
			return
		}
		t, err := s.registry.Register(payload.Container, payload.Bay, payload.Slot)
		if err != nil {
			writeError(writer, http.StatusConflict, err.Error())
			return
		}
		writeJSON(writer, http.StatusCreated, t)
	}
}

func (s *Server) allocateHandler() http.HandlerFunc {
	return func(writer http.ResponseWriter, request *http.Request) {
		allocation, err := s.allocator.AllocateNext()
		if err != nil {
			writeError(writer, http.StatusConflict, err.Error())
			return
		}
		writeJSON(writer, http.StatusOK, allocation)
	}
}

func (s *Server) relocateHandler() http.HandlerFunc {
	return func(writer http.ResponseWriter, request *http.Request) {
		var payload relocateRequest
		if !decodeJSON(writer, request, &payload) {
			return
		}
		if err := s.yardStore.RelocateBays(payload.Moves); err != nil {
			writeError(writer, http.StatusBadRequest, err.Error())
			return
		}
		writeJSON(writer, http.StatusOK, map[string]int{"moved": len(payload.Moves)})
	}
}

func (s *Server) writebackHandler() http.HandlerFunc {
	return func(writer http.ResponseWriter, request *http.Request) {
		var payload writebackRequest
		if !decodeJSON(writer, request, &payload) {
			return
		}
		if err := s.inventorySync.Finalize(payload.Containers); err != nil {
			writeError(writer, http.StatusBadRequest, err.Error())
			return
		}
		writeJSON(writer, http.StatusOK, map[string]int{"counted": len(payload.Containers)})
	}
}

func (s *Server) moveHandler() http.HandlerFunc {
	return func(writer http.ResponseWriter, request *http.Request) {
		var payload moveRequest
		if !decodeJSON(writer, request, &payload) {
			return
		}
		craneObj, ok := s.fleet.Get(payload.Crane)
		if !ok {
			writeError(writer, http.StatusNotFound, "crane not found")
			return
		}
		coord := s.encoder.Read(payload.Coord)
		if err := s.planner.Plan(craneObj, coord); err != nil {
			writeError(writer, http.StatusConflict, err.Error())
			return
		}
		if err := s.planner.Execute(craneObj, coord); err != nil {
			writeError(writer, http.StatusConflict, err.Error())
			return
		}
		if err := s.planner.PositionAt(craneObj, payload.Bay, coord); err != nil {
			writeError(writer, http.StatusConflict, err.Error())
			return
		}
		writeJSON(writer, http.StatusOK, craneObj)
	}
}

func (s *Server) takeoverHandler() http.HandlerFunc {
	return func(writer http.ResponseWriter, request *http.Request) {
		var payload takeoverRequest
		if !decodeJSON(writer, request, &payload) {
			return
		}
		if err := s.console.RequestTakeover(payload.Crane, payload.Operator); err != nil {
			writeError(writer, http.StatusConflict, err.Error())
			return
		}
		craneObj, ok := s.fleet.Get(payload.Crane)
		if ok {
			craneObj.SetManual(true)
		}
		writeJSON(writer, http.StatusOK, map[string]string{"crane": payload.Crane, "operator": payload.Operator})
	}
}

func (s *Server) releaseHandler() http.HandlerFunc {
	return func(writer http.ResponseWriter, request *http.Request) {
		var payload takeoverRequest
		if !decodeJSON(writer, request, &payload) {
			return
		}
		if err := s.console.Finish(payload.Crane); err != nil {
			writeError(writer, http.StatusConflict, err.Error())
			return
		}
		craneObj, ok := s.fleet.Get(payload.Crane)
		if ok {
			craneObj.SetManual(false)
		}
		writeJSON(writer, http.StatusOK, map[string]string{"crane": payload.Crane, "released": "true"})
	}
}

func (s *Server) calibrateHandler() http.HandlerFunc {
	return func(writer http.ResponseWriter, request *http.Request) {
		var payload calibrateRequest
		if !decodeJSON(writer, request, &payload) {
			return
		}
		coord := s.encoder.Read(payload.Coord)
		result := s.calibrator.Result(payload.Crane, coord)
		if err := s.calibrator.WriteBack(result); err != nil {
			writeError(writer, http.StatusConflict, err.Error())
			return
		}
		writeJSON(writer, http.StatusOK, result)
	}
}

func (s *Server) handoverCompleteHandler() http.HandlerFunc {
	return func(writer http.ResponseWriter, request *http.Request) {
		var payload handoverCompleteRequest
		if !decodeJSON(writer, request, &payload) {
			return
		}
		if err := s.fleet.HandoverComplete(payload.Crane, payload.Bay); err != nil {
			writeError(writer, http.StatusNotFound, err.Error())
			return
		}
		craneObj, _ := s.fleet.Get(payload.Crane)
		writeJSON(writer, http.StatusOK, map[string]any{
			"crane": payload.Crane,
			"state": craneObj.StateNow(),
			"bay":   payload.Bay,
		})
	}
}

func (s *Server) dispatchHandler() http.HandlerFunc {
	return func(writer http.ResponseWriter, request *http.Request) {
		var payload dispatchRequest
		if !decodeJSON(writer, request, &payload) {
			return
		}
		session, err := s.dispatcher.DispatchAuto(payload.TaskID)
		if err != nil {
			writeError(writer, http.StatusConflict, err.Error())
			return
		}
		writeJSON(writer, http.StatusOK, map[string]any{
			"task_id": payload.TaskID,
			"session": session.ID,
			"status":  session.Status(),
			"closed":  session.IsClosed(),
		})
	}
}

func (s *Server) dispatchCompleteHandler() http.HandlerFunc {
	return func(writer http.ResponseWriter, request *http.Request) {
		var payload completeRequest
		if !decodeJSON(writer, request, &payload) {
			return
		}
		session, ok := s.registry.SessionByTask(payload.TaskID)
		if !ok {
			writeError(writer, http.StatusNotFound, "no open session for task")
			return
		}
		if err := s.dispatcher.Complete(payload.TaskID, session); err != nil {
			writeError(writer, http.StatusConflict, err.Error())
			return
		}
		writeJSON(writer, http.StatusOK, map[string]any{
			"task_id": payload.TaskID,
			"state":   "done",
		})
	}
}

func (s *Server) recoveryHandler() http.HandlerFunc {
	return func(writer http.ResponseWriter, request *http.Request) {
		recovered, err := s.recovery.Recover(s.yardStore.Snapshot())
		if err != nil {
			writeError(writer, http.StatusConflict, err.Error())
			return
		}
		writeJSON(writer, http.StatusOK, map[string]int{"recovered": recovered})
	}
}

func (s *Server) dedupHandler() http.HandlerFunc {
	return func(writer http.ResponseWriter, request *http.Request) {
		writeJSON(writer, http.StatusOK, map[string]int{"count": s.deduper.Count()})
	}
}

func (s *Server) sessionsHandler() http.HandlerFunc {
	return func(writer http.ResponseWriter, request *http.Request) {
		writeJSON(writer, http.StatusOK, map[string]string{
			"active": strconv.Itoa(s.registry.ActiveSessions()),
		})
	}
}
