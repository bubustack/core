package templating

import (
	"strings"
	"testing"
	"text/template/parse"
)

func TestValidateTemplateStringControlFlow(t *testing.T) {
	const stepsErr = "context 'steps' is not allowed"
	tests := []struct {
		name       string
		expr       string
		allowRange bool
		wantErr    string
	}{
		{"if body", `{{if .inputs.ok}}{{.steps.build}}{{end}}`, false, stepsErr},
		{"if else", `{{if .inputs.ok}}ok{{else}}{{.steps.build}}{{end}}`, false, stepsErr},
		{"with else", `{{with .inputs.item}}ok{{else}}{{.steps.build}}{{end}}`, false, stepsErr},
		{"range allowed", `{{range .inputs.items}}{{.}}{{else}}empty{{end}}`, true, ""},
		{"range disabled", `{{range .inputs.items}}{{.}}{{end}}`, false, "range is not allowed"},
		{"range else", `{{range .inputs.items}}{{.}}{{else}}{{.steps.build}}{{end}}`, true, stepsErr},
		{"inclusion", `{{template "other" .}}`, false, "template inclusion is not supported (other)"},
		{"dig field", `{{dig "build" "name" "" .steps}}`, false, stepsErr},
		{"dig dot", `{{dig "steps" "build" "" .}}`, false, stepsErr},
		{"dig allowed", `{{dig "inputs" "build" "" .}}`, false, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			scope := NewExpressionScope("step", false, false, tt.allowRange, RootInputs)
			err := ValidateTemplateString(tt.expr, scope)
			if tt.wantErr == "" {
				if err != nil {
					t.Fatal(err)
				}
				return
			}
			if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
				t.Fatalf("expected error containing %q, got %v", tt.wantErr, err)
			}
		})
	}
}

func TestValidateJSONTemplatesRejectsNonStringExpression(t *testing.T) {
	scope := NewExpressionScope("step", false, false, false, RootInputs)
	err := ValidateJSONTemplates([]byte(`{"items":[{"$bubuTemplate":42}]}`), scope)
	if err == nil || !strings.Contains(err.Error(), "$.items[0].$bubuTemplate must be a string") {
		t.Fatalf("expected type error at the nested expression, got %v", err)
	}
}

func TestRootNameFromChainedNode(t *testing.T) {
	cmd := &parse.CommandNode{Args: []parse.Node{&parse.FieldNode{Ident: []string{RootSteps}}}}
	for name, base := range map[string]parse.Node{
		"dot":     &parse.DotNode{},
		"command": cmd,
		"pipe":    &parse.PipeNode{Cmds: []*parse.CommandNode{cmd}},
	} {
		t.Run(name, func(t *testing.T) {
			chain := &parse.ChainNode{Node: base, Field: []string{RootSteps, "build"}}
			root, dot, ok := rootNameFromNode(chain)
			if !ok || dot || root != RootSteps {
				t.Fatalf("got root %q, dot=%t, ok=%t", root, dot, ok)
			}
		})
	}
}

func TestValidateTemplateStringRejectsUnknownRoot(t *testing.T) {
	scope := NewExpressionScope("step", false, false, false, RootInputs)
	err := ValidateTemplateString(`{{ .mystery.value }}`, scope)
	if err == nil || !strings.Contains(err.Error(), "unknown context 'mystery'") {
		t.Fatalf("expected unknown root validation error, got %v", err)
	}
}

func TestValidateTemplateStringRejectsIndexBypass(t *testing.T) {
	scope := NewExpressionScope("step", false, false, false, RootInputs)
	err := ValidateTemplateString(`{{ index .steps "build" }}`, scope)
	if err == nil || !strings.Contains(err.Error(), "context 'steps' is not allowed") {
		t.Fatalf("expected steps validation error, got %v", err)
	}
}

func TestValidateTemplateStringRejectsGetBypassViaDotRoot(t *testing.T) {
	scope := NewExpressionScope("step", false, false, false, RootInputs)
	err := ValidateTemplateString(`{{ get . "steps" }}`, scope)
	if err == nil || !strings.Contains(err.Error(), "context 'steps' is not allowed") {
		t.Fatalf("expected steps validation error, got %v", err)
	}
}

func TestValidateJSONTemplatesRejectsOversizedInput(t *testing.T) {
	scope := NewExpressionScope("step", false, false, false, RootInputs)
	raw := `{"value":"` + strings.Repeat("a", maxTemplateValidationJSONBytes) + `"}`
	err := ValidateJSONTemplates([]byte(raw), scope)
	if err == nil || !strings.Contains(err.Error(), "exceeds max validation size") {
		t.Fatalf("expected oversize validation error, got %v", err)
	}
}

func TestValidateTemplateStringAllowsIndexedStepsChainWhenStepsAllowed(t *testing.T) {
	scope := NewExpressionScope("story-output", false, false, false, RootInputs, RootSteps)
	err := ValidateTemplateString(`{{ (index .steps "fetch-feed").output.body }}`, scope)
	if err != nil {
		t.Fatalf("expected indexed step chain to validate when steps are allowed, got %v", err)
	}
}

func TestValidateJSONTemplatesAllowsIndexedStepsChainWhenStepsAllowed(t *testing.T) {
	scope := NewExpressionScope("batch-runtime", false, false, false, RootInputs, RootSteps)
	raw := []byte(`{"userPrompt":"{{ (index .steps \"fetch-feed\").output.body }}"}`)
	err := ValidateJSONTemplates(raw, scope)
	if err != nil {
		t.Fatalf("expected indexed step chain in JSON template to validate when steps are allowed, got %v", err)
	}
}
