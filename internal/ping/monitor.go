package ping

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"slices"
	"strings"
	"sync"
	"time"

	"go-service-monitor/internal/config"
	"go-service-monitor/internal/notify"
)

type Monitor struct {
	cfg      config.Config
	client   *http.Client
	notifier notify.Notifier

	workers int

	// state tracking
	mu     sync.Mutex
	status map[string]bool // service name -> up/down
}

type task struct {
	service config.ServiceSpec
}

type result struct {
	service    config.ServiceSpec
	up         bool
	statusCode int
	latency    time.Duration
	err        error
	checkedAt  time.Time
}

func NewMonitor(cfg config.Config, n notify.Notifier) (*Monitor, error) {
	client := &http.Client{
		Timeout: cfg.TimeoutDur(),
	}
	return &Monitor{
		cfg:      cfg,
		client:   client,
		notifier: n,
		workers:  cfg.Concurrency,
		status:   make(map[string]bool),
	}, nil
}

func (m *Monitor) Start(ctx context.Context) error {
	jobs := make(chan task)
	results := make(chan result)

	// start workers
	wg := &sync.WaitGroup{}
	for i := 0; i < m.workers; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			m.worker(ctx, id, jobs, results)
		}(i + 1)
	}

	// scheduler: per-service ticker
	schedWg := &sync.WaitGroup{}
	for _, s := range m.cfg.Services {
		s := s
		schedWg.Add(1)
		go func() {
			defer schedWg.Done()
			m.scheduleService(ctx, s, jobs)
		}()
	}

	// results handler
	errCh := make(chan error, 1)
	go func() {
		defer close(errCh)
		for {
			select {
			case <-ctx.Done():
				return
			case r := <-results:
				m.handleResult(ctx, r)
			}
		}
	}()

	// wait for shutdown
	<-ctx.Done()
	// stop schedulers by returning from scheduleService via ctx
	schedWg.Wait()
	// close jobs and wait workers
	close(jobs)
	wg.Wait()
	// drain results channel (it will be closed by workers implicitly when exhausted)
	return ctx.Err()
}

func (m *Monitor) scheduleService(ctx context.Context, s config.ServiceSpec, jobs chan<- task) {
	// immediate first run
	select {
	case <-ctx.Done():
		return
	case jobs <- task{service: s}:
	}

	t := time.NewTicker(s.IntervalDur())
	defer t.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			select {
			case <-ctx.Done():
				return
			case jobs <- task{service: s}:
			}
		}
	}
}

func (m *Monitor) worker(ctx context.Context, id int, jobs <-chan task, results chan<- result) {
	for {
		select {
		case <-ctx.Done():
			return
		case j, ok := <-jobs:
			if !ok {
				return
			}
			res := m.checkOnce(ctx, j.service)
			select {
			case <-ctx.Done():
				return
			case results <- res:
			}
		}
	}
}

func (m *Monitor) checkOnce(ctx context.Context, s config.ServiceSpec) result {
	req, err := http.NewRequestWithContext(ctx, s.Method, s.URL, nil)
	if err != nil {
		return result{service: s, up: false, err: err, checkedAt: time.Now()}
	}
	for k, v := range s.Headers {
		req.Header.Set(k, v)
	}
	start := time.Now()
	resp, err := m.client.Do(req)
	lat := time.Since(start)
	if err != nil {
		return result{service: s, up: false, err: err, latency: lat, checkedAt: time.Now()}
	}
	defer resp.Body.Close()

	ok := slices.Contains(s.ExpectStatus, resp.StatusCode)
	return result{
		service:    s,
		up:         ok,
		statusCode: resp.StatusCode,
		latency:    lat,
		err:        nil,
		checkedAt:  time.Now(),
	}
}

func (m *Monitor) handleResult(ctx context.Context, r result) {
	prev, known := m.getStatus(r.service.Name)
	if !known || prev != r.up {
		// state change: notify
		state := map[bool]string{true: "UP ✅", false: "DOWN ❌"}[r.up]
		title := fmt.Sprintf("%s is %s", r.service.Name, state)
		var details []string
		details = append(details, fmt.Sprintf("URL: %s", r.service.URL))
		details = append(details, fmt.Sprintf("Checked: %s", r.checkedAt.Format(time.RFC3339)))
		if r.err != nil {
			details = append(details, fmt.Sprintf("Error: %v", r.err))
		} else {
			details = append(details, fmt.Sprintf("Status: %d", r.statusCode))
			details = append(details, fmt.Sprintf("Latency: %s", r.latency.Round(time.Millisecond)))
			details = append(details, fmt.Sprintf("Expect: %v", r.service.ExpectStatus))
		}
		msg := strings.Join(details, "\n")
		if m.notifier != nil {
			if err := m.notifier.Notify(ctx, title, msg); err != nil {
				log.Printf("notify error: %v", err)
			}
		}
	}
	// log every check
	if r.err != nil {
		log.Printf("[%s] DOWN err=%v latency=%s", r.service.Name, r.err, r.latency.Round(time.Millisecond))
	} else {
		state := "DOWN"
		if r.up {
			state = "UP"
		}
		log.Printf("[%s] %s code=%d latency=%s", r.service.Name, state, r.statusCode, r.latency.Round(time.Millisecond))
	}
	m.setStatus(r.service.Name, r.up)
}

func (m *Monitor) getStatus(name string) (bool, bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	val, ok := m.status[name]
	return val, ok
}

func (m *Monitor) setStatus(name string, up bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.status[name] = up
}
