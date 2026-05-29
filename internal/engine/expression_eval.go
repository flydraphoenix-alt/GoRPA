package engine

import (
	"regexp"
	"strconv"

	"github.com/expr-lang/expr"
)

type ExpressionEval struct{}

func NewExpressionEval() *ExpressionEval {
	return &ExpressionEval{}
}

var templateRe = regexp.MustCompile(`\$\{([^}]+)\}`)

func (ee *ExpressionEval) SafeEval(expression string, variables map[string]any) bool {
	resolved := templateRe.ReplaceAllStringFunc(expression, func(match string) string {
		path := match[2 : len(match)-1]
		if val, ok := variables[path]; ok {
			return strconv.Quote(fmtAny(val))
		}
		return match
	})

	vars := make(map[string]any)
	for k, v := range variables {
		vars[k] = v
	}

	program, err := expr.Compile(resolved, expr.Env(vars))
	if err != nil {
		return false
	}

	result, err := expr.Run(program, vars)
	if err != nil {
		return false
	}

	if b, ok := result.(bool); ok {
		return b
	}
	return false
}

func fmtAny(v any) string {
	switch v {
	case nil:
		return ""
	case true, false:
		return strconv.FormatBool(v.(bool))
	default:
		switch v.(type) {
		case int:
			return strconv.Itoa(v.(int))
		case int64:
			return strconv.FormatInt(v.(int64), 10)
		case float64:
			return strconv.FormatFloat(v.(float64), 'f', -1, 64)
		case string:
			return v.(string)
		}
	}
	return ""
}