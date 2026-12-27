// Package build reads the same product metadata used by wails3 update build-assets.
package build

import (
	_ "embed"
	"fmt"

	"gopkg.in/yaml.v3"
)

//go:embed config.yml
var config []byte

type Info struct {
	ProductName string `yaml:"productName"`
	CompanyName string `yaml:"companyName"`
	Copyright   string `yaml:"copyright"`
	Version     string `yaml:"version"`
}

func ReadInfo() (Info, error) {
	var cfg struct {
		Info Info `yaml:"info"`
	}
	if err := yaml.Unmarshal(config, &cfg); err != nil {
		return Info{}, fmt.Errorf("build/config.yml: %w", err)
	}
	if cfg.Info.ProductName == "" || cfg.Info.Version == "" {
		return Info{}, fmt.Errorf("build/config.yml requires info.productName and info.version")
	}
	return cfg.Info, nil
}
