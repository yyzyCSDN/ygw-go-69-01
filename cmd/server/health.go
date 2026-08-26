package main

import (
	"encoding/json"
	"net/http"
)

func (s *Server) healthHandler() http.HandlerFunc {
	return func(writer http.ResponseWriter, request *http.Request) {
		writer.Header().Set("Content-Type", "application/json")
		writer.WriteHeader(http.StatusOK)
		_ = json.NewEncoder(writer).Encode(map[string]string{"status": "ok"})
	}
}

func (s *Server) statusHandler() http.HandlerFunc {
	return func(writer http.ResponseWriter, request *http.Request) {
		writer.Header().Set("Content-Type", "application/json")
		payload := map[string]any{
			"tasks":           s.registry.List(""),
			"bays":            s.yardStore.Bays(),
			"cranes":          s.monitor.Report(),
			"manual":          s.console.Status(),
			"handover_events": s.console.RecentEvents(),
			"dedup_count":     s.deduper.Count(),
			"completions":     s.registry.Completions(),
			"open_sessions":   s.registry.ActiveSessions(),
			"encoder_step":    s.encoder.Offset(1),
		}
		_ = json.NewEncoder(writer).Encode(payload)
	}
}

func (s *Server) consoleHandler() http.HandlerFunc {
	return func(writer http.ResponseWriter, request *http.Request) {
		writer.Header().Set("Content-Type", "text/html; charset=utf-8")
		http.ServeFile(writer, request, s.consolePath)
	}
}
