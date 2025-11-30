package builder

type RuleKind int

const (
	RuleBuiltIn RuleKind = iota
	RuleCustomExpr
)

func (k RuleKind) String() string {
	switch k {
	case RuleBuiltIn:
		return "builtin"
	case RuleCustomExpr:
		return "custom"
	default:
		return "unknown"
	}
}

func (k RuleKind) MarshalJSON() ([]byte, error) {
	return []byte(`"` + k.String() + `"`), nil
}

type RuleSchema struct {
	Kind    RuleKind       `json:"kind"`
	Name    string         `json:"name,omitempty"`
	Expr    string         `json:"expr,omitempty"`
	Message string         `json:"message,omitempty"`
	Meta    map[string]any `json:"meta,omitempty"`
}

func NewBuiltInRule(name string, meta map[string]any) RuleSchema {
	return RuleSchema{
		Kind: RuleBuiltIn,
		Name: name,
		Meta: meta,
	}
}

func NewCustomRule(expr, message string) RuleSchema {
	return RuleSchema{
		Kind:    RuleCustomExpr,
		Name:    "custom",
		Expr:    expr,
		Message: message,
	}
}
