package logger

type Option func(*Config)

type Config struct {
	level  string
	asJSON bool
}

func defaultConfig() *Config {
	return &Config{
		level:  "info",
		asJSON: true,
	}
}

func WithLevel(level string) Option {
	return func(c *Config) {
		c.level = level
	}
}

func WithJSON(asJSON bool) Option {
	return func(c *Config) {
		c.asJSON = asJSON
	}
}
