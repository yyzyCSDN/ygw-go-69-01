package main

import (
	"context"
	"errors"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"yardcrane/internal/crane"
	"yardcrane/internal/dedup"
	"yardcrane/internal/handover"
	"yardcrane/internal/interlock"
	"yardcrane/internal/pos"
	"yardcrane/internal/task"
	"yardcrane/internal/yard"
)

type Server struct {
	cfg           *Config
	registry      *task.Registry
	yardStore     *yard.Yard
	fleet         *crane.Fleet
	guard         *interlock.Guard
	manager       *handover.Manager
	table         *pos.Table
	calibrator    *pos.Calibrator
	planner       *crane.MovePlanner
	allocator     *task.Allocator
	dispatcher    *task.Dispatcher
	recovery      *task.Recovery
	inventorySync *task.InventorySync
	deduper       *dedup.Deduper
	monitor       *crane.Monitor
	console       *handover.Console
	consolePath   string
	encoder       *pos.Encoder
}

func NewServer(cfg *Config) (*Server, error) {
	if cfg == nil {
		return nil, errors.New("config is required")
	}
	dir := cfg.DataDir
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, err
	}
	deduper := dedup.New()
	registry := task.NewRegistry(deduper)
	yardStore := yard.NewYard()
	if err := seedYard(yardStore); err != nil {
		return nil, err
	}
	fleet := crane.NewFleet()
	if err := seedFleet(fleet, cfg.CraneCount); err != nil {
		return nil, err
	}
	guard := interlock.NewGuard(cfg.SafeDistance)
	manager := handover.NewManager()
	table := pos.NewTable()
	calibrator := pos.NewCalibrator(table)
	planner := crane.NewMovePlanner(guard, table, fleet)
	allocator := task.NewAllocator(registry, yardStore, fleet)
	dispatcher := task.NewDispatcher(registry, planner, manager, fleet, yardStore)
	recovery := task.NewRecovery(registry, yardStore)
	inventory := yard.NewInventory(yardStore)
	inventorySync := task.NewInventorySync(inventory)
	console := handover.NewConsole(manager)
	monitor := crane.NewMonitor(fleet)
	server := &Server{
		cfg:           cfg,
		registry:      registry,
		yardStore:     yardStore,
		fleet:         fleet,
		guard:         guard,
		manager:       manager,
		table:         table,
		calibrator:    calibrator,
		planner:       planner,
		allocator:     allocator,
		dispatcher:    dispatcher,
		recovery:      recovery,
		inventorySync: inventorySync,
		deduper:       deduper,
		monitor:       monitor,
		console:       console,
		consolePath:   filepath.Join("web", "console.html"),
		encoder:       pos.NewEncoder(0, 1),
	}
	return server, nil
}

func seedYard(yardStore *yard.Yard) error {
	bays := []struct {
		id   string
		name string
		rows int
		cols int
	}{
		{"B01", "一号贝区", 3, 6},
		{"B02", "二号贝区", 3, 6},
		{"B03", "三号贝区", 3, 6},
		{"B04", "四号贝区", 3, 6},
	}
	for _, bay := range bays {
		if err := yardStore.AddBay(bay.id, bay.name, bay.rows, bay.cols); err != nil {
			return err
		}
	}
	return nil
}

func seedFleet(fleet *crane.Fleet, count int) error {
	tracks := []string{"T1", "T2"}
	for index := 0; index < count; index++ {
		track := tracks[index%len(tracks)]
		id := "C" + string(rune('1'+index))
		if err := fleet.Add(crane.NewCrane(id, track, 10+index*40)); err != nil {
			return err
		}
	}
	return nil
}

func (s *Server) registerRoutes(mux *http.ServeMux) {
	mux.HandleFunc("/", s.consoleHandler())
	mux.HandleFunc("/healthz", s.healthHandler())
	mux.HandleFunc("/api/v1/status", s.statusHandler())
	mux.HandleFunc("/api/v1/tasks", s.registerTaskHandler())
	mux.HandleFunc("/api/v1/allocate", s.allocateHandler())
	mux.HandleFunc("/api/v1/dispatch", s.dispatchHandler())
	mux.HandleFunc("/api/v1/dispatch/complete", s.dispatchCompleteHandler())
	mux.HandleFunc("/api/v1/bays/relocate", s.relocateHandler())
	mux.HandleFunc("/api/v1/inventory/writeback", s.writebackHandler())
	mux.HandleFunc("/api/v1/cranes/move", s.moveHandler())
	mux.HandleFunc("/api/v1/handover/takeover", s.takeoverHandler())
	mux.HandleFunc("/api/v1/handover/release", s.releaseHandler())
	mux.HandleFunc("/api/v1/handover/complete", s.handoverCompleteHandler())
	mux.HandleFunc("/api/v1/pos/calibrate", s.calibrateHandler())
	mux.HandleFunc("/api/v1/recovery", s.recoveryHandler())
	mux.HandleFunc("/api/v1/dedup", s.dedupHandler())
	mux.HandleFunc("/api/v1/sessions", s.sessionsHandler())
}

func (s *Server) Run(ctx context.Context) error {
	mux := http.NewServeMux()
	s.registerRoutes(mux)
	httpServer := &http.Server{
		Addr:              s.cfg.Addr,
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
	}
	errChannel := make(chan error, 1)
	go func() {
		errChannel <- httpServer.ListenAndServe()
	}()
	select {
	case <-ctx.Done():
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		return httpServer.Shutdown(shutdownCtx)
	case err := <-errChannel:
		if errors.Is(err, http.ErrServerClosed) {
			return nil
		}
		return err
	}
}
