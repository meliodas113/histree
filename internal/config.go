package internal

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"time"
)

// Config holds user configuration
type Config struct {
	SandboxDir    string        `json:"sandbox_dir"`
	DateFormat    string        `json:"date_format"`
	CacheDuration time.Duration `json:"cache_duration"`
	Verbose       bool          `json:"verbose"`
	Theme         ThemeConfig   `json:"theme"`
	GitMode       bool          `json:"git_mode"`
	FileMode      bool          `json:"file_mode"`
}

// ThemeConfig holds TUI theme settings
type ThemeConfig struct {
	PrimaryColor   string `json:"primary_color"`
	SecondaryColor string `json:"secondary_color"`
	BorderStyle    string `json:"border_style"`
}

// DefaultConfig returns default configuration
func DefaultConfig() *Config {
	return &Config{
		SandboxDir:    filepath.Join(os.TempDir(), "histree-sandbox"),
		DateFormat:    "2006-01-02 15:04",
		CacheDuration: 5 * time.Minute,
		Verbose:       false,
		Theme: ThemeConfig{
			PrimaryColor:   "cyan",
			SecondaryColor: "yellow",
			BorderStyle:    "double",
		},
		GitMode:  true,
		FileMode: true,
	}
}

// LoadConfig loads configuration from file or creates default
func LoadConfig() (*Config, error) {
	configPath, err := getConfigPath()
	if err != nil {
		return nil, fmt.Errorf("failed to get config path: %w", err)
	}

	// Try to load existing config
	if _, err := os.Stat(configPath); err == nil {
		file, err := os.Open(configPath)
		if err != nil {
			return nil, fmt.Errorf("failed to open config file: %w", err)
		}
		defer file.Close()

		var config Config
		if err := json.NewDecoder(file).Decode(&config); err != nil {
			return nil, fmt.Errorf("failed to decode config: %w", err)
		}
		return &config, nil
	}

	// Create default config
	config := DefaultConfig()
	if err := SaveConfig(config); err != nil {
		return nil, fmt.Errorf("failed to save default config: %w", err)
	}

	return config, nil
}

// SaveConfig saves configuration to file
func SaveConfig(config *Config) error {
	configPath, err := getConfigPath()
	if err != nil {
		return fmt.Errorf("failed to get config path: %w", err)
	}

	// Ensure config directory exists
	configDir := filepath.Dir(configPath)
	if err := os.MkdirAll(configDir, 0755); err != nil {
		return fmt.Errorf("failed to create config directory: %w", err)
	}

	file, err := os.Create(configPath)
	if err != nil {
		return fmt.Errorf("failed to create config file: %w", err)
	}
	defer file.Close()

	encoder := json.NewEncoder(file)
	encoder.SetIndent("", "  ")
	if err := encoder.Encode(config); err != nil {
		return fmt.Errorf("failed to encode config: %w", err)
	}

	return nil
}

// getConfigPath returns the path to the configuration file
func getConfigPath() (string, error) {
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("failed to get home directory: %w", err)
	}

	// Cross-platform config directory
	configDir := filepath.Join(homeDir, ".config", "histree")
	return filepath.Join(configDir, "config.json"), nil
}

// UpdateConfig updates specific configuration values
func UpdateConfig(updates map[string]interface{}) error {
	config, err := LoadConfig()
	if err != nil {
		return err
	}

	// Apply updates
	for key, value := range updates {
		switch key {
		case "sandbox_dir":
			if str, ok := value.(string); ok {
				config.SandboxDir = str
			}
		case "date_format":
			if str, ok := value.(string); ok {
				config.DateFormat = str
			}
		case "cache_duration":
			if duration, ok := value.(time.Duration); ok {
				config.CacheDuration = duration
			}
		case "verbose":
			if b, ok := value.(bool); ok {
				config.Verbose = b
			}
		case "git_mode":
			if b, ok := value.(bool); ok {
				config.GitMode = b
			}
		case "file_mode":
			if b, ok := value.(bool); ok {
				config.FileMode = b
			}
		}
	}

	return SaveConfig(config)
}
