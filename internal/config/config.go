package config

import (
	"fmt"
	"gopkg.in/yaml.v3"
	"multi-chain-dex-indexer/internal/chain"
	"os"
	"time"
)

// Config is the root configuration model loaded from configs/config.yaml.
type Config struct {
	App       AppConfig                 `yaml:"app"`
	Redis     RedisConfig               `yaml:"redis"`
	Chains    map[string]ChainConfig    `yaml:"chains"`
	Protocols map[string]ProtocolConfig `yaml:"protocols"`
	Processor ProcessorConfig           `yaml:"processor"`
	Logging   LoggingConfig             `yaml:"logging"`
	Storage   StorageConfig             `yaml:"storage"`
	Kafka     KafkaConfig               `yaml:"kafka"`
}

type AppConfig struct {
	Name    string `yaml:"name"`
	Version string `yaml:"version"`
	Port    int    `yaml:"port"`
}

type RedisConfig struct {
	Host         string `yaml:"host"`
	Port         int    `yaml:"port"`
	Password     string `yaml:"password"`
	DB           int    `yaml:"db"`
	MaxRetries   int    `yaml:"maxRetries"`
	PoolSize     int    `yaml:"poolSize"`
	DialTimeout  int    `yaml:"dialTimeout"`
	ReadTimeout  int    `yaml:"readTimeout"`
	WriteTimeout int    `yaml:"writeTimeout"`
	MinIdleConns int    `yaml:"minIdleConns"`
}

type ChainConfig struct {
	Enabled     bool   `yaml:"enabled"`
	RPCEndpoint string `yaml:"rpc_endpoint"`
	ChainID     string `yaml:"chain_id"`
	BatchSize   int    `yaml:"batch_size"`
	Timeout     int    `yaml:"timeout"`
	RetryCount  int    `yaml:"retry_count"`
	StartBlock  int64  `yaml:"start_block"`
}

type ProtocolConfig struct {
	Enabled           bool     `yaml:"enabled"`
	Chain             string   `yaml:"chain"`
	ContractAddresses []string `yaml:"contract_addresses"`
}

type ProcessorConfig struct {
	BatchSize     int `yaml:"batch_size"`
	MaxConcurrent int `yaml:"max_concurrent"`
	RetryDelay    int `yaml:"retry_delay"`
	MaxRetries    int `yaml:"max_retries"`
}

type LoggingConfig struct {
	Level  string `yaml:"level"`
	Format string `yaml:"format"`
	Output string `yaml:"output"`
}

type StorageConfig struct {
	Type   string       `yaml:"type"`
	MySQL  MySQLConfig  `yaml:"mysql"`
	Influx InfluxConfig `yaml:"influxdb"`
}

type MySQLConfig struct {
	Host           string `yaml:"host"`
	Port           int    `yaml:"port"`
	Username       string `yaml:"username"`
	Password       string `yaml:"password"`
	Database       string `yaml:"database"`
	Charset        string `yaml:"charset"`
	MaxOpenConns   int    `yaml:"max_open_conns"`
	MaxIdleConns   int    `yaml:"max_idle_conns"`
	ConnMaxSeconds int    `yaml:"conn_max_lifetime"`
}

type InfluxConfig struct {
	URL       string `yaml:"url"`
	Token     string `yaml:"token"`
	Org       string `yaml:"org"`
	Bucket    string `yaml:"bucket"`
	BatchSize int    `yaml:"batch_size"`
	FlushTime int    `yaml:"flush_time"`
	Precision string `yaml:"precision"`
}

// KafkaConfig holds producer settings; keep durations in milliseconds for YAML simplicity.
type KafkaConfig struct {
	Brokers           []string `yaml:"brokers"`
	Topic             string   `yaml:"topic"`
	ClientID          string   `yaml:"client_id"`
	Acks              string   `yaml:"acks"`
	Compression       string   `yaml:"compression"`
	BatchSize         int      `yaml:"batch_size"`
	FlushIntervalMs   int      `yaml:"flush_interval_ms"`
	LingerMs          int      `yaml:"linger_ms"`
	MaxRetries        int      `yaml:"max_retries"`
	MaxInFlight       int      `yaml:"max_in_flight"`
	EnableIdempotence bool     `yaml:"enable_idempotence"`
}

type EngineConfig struct {
	BatchSize        int                              `json:"batch_size"`
	ProcessInterval  time.Duration                    `json:"process_interval"`
	MaxRetries       int                              `json:"max_retries"`
	ConcurrentChains int                              `json:"concurrent_chains"`
	RealTimeMode     bool                             `json:"real_time_mode"`
	ChainConfig      map[chain.ChainType]*ChainConfig `yaml:"chain_config"`
}

// Load reads a YAML file into Config.
func LoadConfig(path string) (*Config, error) {
	content, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read config: %w", err)
	}

	var cfg Config
	if err := yaml.Unmarshal(content, &cfg); err != nil {
		return nil, fmt.Errorf("unmarshal config: %w", err)
	}

	return &cfg, nil
}
