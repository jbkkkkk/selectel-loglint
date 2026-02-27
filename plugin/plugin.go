package main

import (
	"github.com/jbkkkkk/selectel-loglint/pkg/analyzer"

	"github.com/golangci/plugin-module-register/register"
	"golang.org/x/tools/go/analysis"
)

func init() {
	register.Plugin("loglint", New)
}

type modulePlugin struct {
	cfg analyzer.Config
}

// New is the module plugin entrypoint for golangci-lint.
// settings comes from linters.settings.custom.<linter>.settings in golangci-lint config.
func New(settings any) (register.LinterPlugin, error) {
	cfg := analyzer.GetDefaultConfig()
	if m, ok := settings.(map[string]any); ok {
		// Apply rules configuration
		if rules, ok := m["rules"].(map[string]any); ok {
			if lowercaseStart, ok := rules["lowercase_start"].(bool); ok {
				cfg.Rules.LowercaseStart = lowercaseStart
			}
			if englishOnly, ok := rules["english_only"].(bool); ok {
				cfg.Rules.EnglishOnly = englishOnly
			}
			if noSpecials, ok := rules["no_specials"].(bool); ok {
				cfg.Rules.NoSpecials = noSpecials
			}
			if sensitive, ok := rules["sensitive"].(bool); ok {
				cfg.Rules.Sensitive = sensitive
			}
		}
		
		// Apply sensitive configuration
		if sensitive, ok := m["sensitive"].(map[string]any); ok {
			if keywords, ok := sensitive["keywords"].([]any); ok {
				cfg.Sensitive.Keywords = make([]string, len(keywords))
				for i, kw := range keywords {
					if kwStr, ok := kw.(string); ok {
						cfg.Sensitive.Keywords[i] = kwStr
					}
				}
			}
		}
	}
	
	return &modulePlugin{cfg: cfg}, nil
}

func (p *modulePlugin) BuildAnalyzers() ([]*analysis.Analyzer, error) {
	analyzer.SetConfig(p.cfg)
	return []*analysis.Analyzer{analyzer.New()}, nil
}

func (p *modulePlugin) GetLoadMode() string {
	return register.LoadModeSyntax
}
