package config

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/pelletier/go-toml/v2"
)

// Config represents the application configuration
type Config struct {
	NotesPath string `toml:"notes_path"`
}

// DefaultConfig returns a configuration with default values
func DefaultConfig() Config {
	return Config{
		NotesPath: "~/notes",
	}
}

// Load loads the configuration from a config file
// It checks the current working directory for .notekeeper.toml
func Load() (Config, error) {
	config := DefaultConfig()

	// Try to find config file in current directory
	configPath := ".notekeeper.toml"
	if _, err := os.Stat(configPath); err == nil {
		// File exists, load it
		data, err := os.ReadFile(configPath)
		if err != nil {
			return config, fmt.Errorf("failed to read config file: %w", err)
		}

		if err := toml.Unmarshal(data, &config); err != nil {
			return config, fmt.Errorf("failed to parse config file: %w", err)
		}

		// Expand home directory path
		expandedPath, err := ExpandPath(config.NotesPath)
		if err != nil {
			return config, fmt.Errorf("failed to expand path: %w", err)
		}
		config.NotesPath = expandedPath

		return config, nil
	}

	// No config file found, expand default path
	expandedPath, err := ExpandPath(config.NotesPath)
	if err != nil {
		return config, fmt.Errorf("failed to expand default path: %w", err)
	}
	config.NotesPath = expandedPath

	return config, nil
}

// ExpandPath expands ~ to home directory and returns absolute path
func ExpandPath(path string) (string, error) {
	if path == "" {
		return "", fmt.Errorf("path cannot be empty")
	}

	// Expand home directory
	if path[0] == '~' {
		homeDir, err := os.UserHomeDir()
		if err != nil {
			return "", fmt.Errorf("failed to get home directory: %w", err)
		}
		path = filepath.Join(homeDir, path[1:])
	}

	return path, nil
}

// Save saves the configuration to a config file
func (c Config) Save(filepath string) error {
	data, err := toml.Marshal(c)
	if err != nil {
		return fmt.Errorf("failed to marshal config: %w", err)
	}

	if err := os.WriteFile(filepath, data, 0644); err != nil {
		return fmt.Errorf("failed to write config file: %w", err)
	}

	return nil
}

// Validate checks if the configuration is valid
func (c Config) Validate() error {
	if c.NotesPath == "" {
		return fmt.Errorf("notes_path cannot be empty")
	}
	return nil
}
