package analyzer

type Config struct {
	Rules     RulesConfig     `yaml:"rules"`
	Sensitive SensitiveConfig `yaml:"sensitive"`
}

type RulesConfig struct {
	LowercaseStart bool `yaml:"lowercase_start"`
	EnglishOnly    bool `yaml:"english_only"`
	NoSpecials     bool `yaml:"no_specials"`
	Sensitive      bool `yaml:"sensitive"`
}

type SensitiveConfig struct {
	Keywords []string `yaml:"keywords"`
}

func GetDefaultConfig() Config {
	return Config{
		Rules: RulesConfig{
			LowercaseStart: true,
			EnglishOnly:    true,
			NoSpecials:     true,
			Sensitive:      true,
		},
		Sensitive: SensitiveConfig{
			Keywords: []string{
				"password",
				"passwd",
				"pwd",
				"secret",
				"token",
				"apikey",
				"api_key",
				"credential",
				"credentials",
				"auth",
				"authorization",
				"private_key",
				"privatekey",
				"access_key",
				"accesskey",
				"bearer",
				"jwt",
				"ssn",
				"credit_card",
				"creditcard",
				"cvv",
				"pin",
			},
		},
	}
}
