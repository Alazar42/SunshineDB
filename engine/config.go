package engine

type Config struct {
	PageSize  int
	DataPath  string
	MaxMemory int64
}

func DefaultConfig() *Config {
	return &Config{
		PageSize:  4096,
		DataPath:  "./data",
		MaxMemory: 1024 * 1024 * 100, // 100MB
	}
}
