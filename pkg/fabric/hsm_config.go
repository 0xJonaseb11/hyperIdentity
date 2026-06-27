package fabric

import "fmt"

type HSMConfig struct {
	Enabled     bool   `yaml:"enabled"`
	LibraryPath string `yaml:"library_path" validate:"required_with=Enabled"`
	Pin         string `yaml:"pin" validate:"required_with=Enabled"`
	TokenLabel  string `yaml:"token_label" validate:"required_with=Enabled"`
	KeyLabel    string `yaml:"key_label" validate:"required_with=Enabled"`
}

func (c HSMConfig) Validate() error {
	if !c.Enabled {
		return nil
	}
	if c.LibraryPath == "" {
		return fmt.Errorf("hsm library_path is required when HSM is enabled")
	}
	if c.Pin == "" {
		return fmt.Errorf("hsm pin is required when HSM is enabled")
	}
	if c.TokenLabel == "" {
		return fmt.Errorf("hsm token_label is required when HSM is enabled")
	}
	if c.KeyLabel == "" {
		return fmt.Errorf("hsm key_label is required when HSM is enabled")
	}
	return nil
}
