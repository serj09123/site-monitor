package config

import (
	"fmt"
	"os"
	"time"

	"gopkg.in/yaml.v3"
)

type Config struct {
	PollInterval string        `yaml:"poll_interval"`
	Timeout      string        `yaml:"timeout"`
	Concurrency  int           `yaml:"concurrency"`
	Telegram     Telegram      `yaml:"telegram"`
	Services     []ServiceSpec `yaml:"services"`

	// computed fields
	pollEvery time.Duration `yaml:"-"`
	timeout   time.Duration `yaml:"-"`
}

type Telegram struct {
	BotToken string `yaml:"bot_token"`
	ChatID   string `yaml:"chat_id"`
}

type ServiceSpec struct {
	Name         string            `yaml:"name"`
	URL          string            `yaml:"url"`
	Method       string            `yaml:"method"`
	Headers      map[string]string `yaml:"headers"`
	ExpectStatus []int             `yaml:"expect_status"`
	Interval     string            `yaml:"interval"` // optional override

	// computed
	interval time.Duration `yaml:"-"`
}

func (c *Config) PollEvery() time.Duration  { return c.pollEvery }
func (c *Config) TimeoutDur() time.Duration { return c.timeout }

func (s *ServiceSpec) IntervalDur() time.Duration { return s.interval }

func Load(path string) (*Config, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read config: %w", err)
	}

	var cfg Config
	if err := yaml.Unmarshal(b, &cfg); err != nil {
		return nil, fmt.Errorf("parse yaml: %w", err)
	}

	// defaults
	if cfg.PollInterval == "" {
		cfg.PollInterval = "10s"
	}
	if cfg.Timeout == "" {
		cfg.Timeout = "5s"
	}
	if cfg.Concurrency <= 0 {
		cfg.Concurrency = 5
	}

	pe, err := time.ParseDuration(cfg.PollInterval)
	if err != nil {
		return nil, fmt.Errorf("invalid poll_interval: %w", err)
	}
	to, err := time.ParseDuration(cfg.Timeout)
	if err != nil {
		return nil, fmt.Errorf("invalid timeout: %w", err)
	}
	cfg.pollEvery = pe
	cfg.timeout = to

	for i := range cfg.Services {
		s := &cfg.Services[i]
		if s.Name == "" {
			return nil, fmt.Errorf("service #%d: name is required", i)
		}
		if s.URL == "" {
			return nil, fmt.Errorf("service %q: url is required", s.Name)
		}
		if s.Method == "" {
			s.Method = "GET"
		}
		if len(s.ExpectStatus) == 0 {
			s.ExpectStatus = []int{200}
		}
		if s.Interval != "" {
			d, err := time.ParseDuration(s.Interval)
			if err != nil {
				return nil, fmt.Errorf("service %q: invalid interval: %w", s.Name, err)
			}
			s.interval = d
		} else {
			s.interval = cfg.pollEvery
		}
		if s.Headers == nil {
			s.Headers = map[string]string{}
		}
	}

	return &cfg, nil
}
