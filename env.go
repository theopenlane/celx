package celx

import (
	"slices"

	"cel.dev/cel-go/cel"
	"cel.dev/cel-go/ext"
)

// NewEnv builds a CEL environment from the provided config and variable declarations
func NewEnv(cfg EnvConfig, vars ...cel.EnvOption) (*cel.Env, error) {
	envOpts := append(slices.Clone(vars),
		cel.ParserRecursionLimit(cfg.ParserRecursionLimit),
		cel.ParserExpressionSizeLimit(cfg.ParserExpressionSizeLimit),
		cel.CrossTypeNumericComparisons(cfg.CrossTypeNumericComparisons),
		// add extensions for parsing
		ext.Strings(),
		indexByFunc,
		paragraphsFunc,
		mergeFunc,
	)

	if cfg.ComprehensionNestingLimit > 0 {
		envOpts = append(envOpts, cel.ASTValidators(cel.ValidateComprehensionNestingLimit(cfg.ComprehensionNestingLimit)))
	}

	if cfg.IdentifierEscapeSyntax {
		envOpts = append(envOpts, cel.EnableIdentifierEscapeSyntax())
	}

	if cfg.ExtendedValidations {
		envOpts = append(envOpts, cel.ExtendedValidations())
	}

	if cfg.OptionalTypes {
		envOpts = append(envOpts, cel.OptionalTypes())
	}

	if cfg.MacroCallTracking {
		envOpts = append(envOpts, cel.EnableMacroCallTracking())
	}

	return cel.NewEnv(envOpts...)
}
