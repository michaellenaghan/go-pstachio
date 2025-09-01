package parser

import (
	"errors"
	"strconv"
	"testing"

	"github.com/michaellenaghan/go-pstachio/lexer"
)

func TestParser_Parse_Success(t *testing.T) {
	tests := []struct {
		input string
	}{
		{
			input: "",
		},
		{
			input: "xxx",
		},
		{
			input: "\nxxx\n",
		},
		{
			input: "\txxx\t",
		},
		{
			input: "{xxx}", // Note: single brace has no special meaning
		},
		{
			input: "xxx{{!}}xxx",
		},
		{
			input: "xxx{{! }}xxx",
		},
		{
			input: "xxx{{!\n}}xxx",
		},
		{
			input: "xxx{{! This is a comment }}xxx",
		},
		{
			input: "xxx{{! This is a comment }}xxx",
		},
		{
			input: "{{.}}",
		},
		{
			input: "{{somevar}}",
		},
		{
			input: "{{ somevar }}",
		},
		{
			input: "{{\tsomevar\t}}",
		},
		{
			input: "{{\nsomevar\n}}",
		},
		{
			input: "{{_somevar}}",
		},
		{
			input: "{{somevar_}}",
		},
		{
			input: "{{some_var}}",
		},
		{
			input: "{{some123var}}",
		},
		{
			input: "{{somevar123}}",
		},
		{
			input: "{{some.var}}",
		},
		{
			input: "{{#somevar}}{{/somevar}}",
		},
		{
			input: "{{# somevar }}{{/ somevar }}",
		},
		{
			input: "{{#\tsomevar\t}}{{/\tsomevar\t}}",
		},
		{
			input: "{{#\nsomevar\n}}{{/\nsomevar\n}}",
		},
		{
			input: "{{#some.var}}{{/some.var}}",
		},
		{
			input: "{{^somevar}}{{/somevar}}",
		},
		{
			input: "{{^some.var}}{{/some.var}}",
		},
		{
			input: "{{^ some.var }}{{/ some.var }}",
		},
		{
			input: "{{^\tsome.var\t}}{{/\tsome.var\t}}",
		},
		{
			input: "{{^\nsome.var\n}}{{/\nsome.var\n}}",
		},
		{
			input: "{{#some}}{{^var}} {{some.var}} {{/var}}{{/some}}",
		},
		{
			input: "{{^some}}{{#var}} {{some.var}} {{/var}}{{/some}}",
		},
		{
			input: "{{>some/path.txt}}",
		},
		{
			input: "{{> some/path.txt }}",
		},
		{
			input: "{{>\tsome/path.txt\t}}",
		},
		{
			input: "{{>\nsome/path.txt\n}}",
		},
		{
			input: "{{>./some/path.txt}}",
		},
		{
			input: "{{>../some/path.txt}}",
		},
		{
			input: "{{>{{some.var}}}}",
		},
		{
			input: "{{> {{ some.var }} }}",
		},
		{
			input: "{{>\t{{\tsome.var\t}}\t}}",
		},
		{
			input: "{{>\n{{\nsome.var\n}}\n}}",
		},
		{
			input: "{{>some/{{some.var}}/path.txt}}",
		},
		{
			input: "  {{#some}}  \n{{var}}\n  {{/some}}",
		},
		{
			input: "  {{#some}}  \n{{var}}\n  {{/some}}  \n",
		},
		{
			input: "  {{#some}}  \n  {{var}}\n  {{/some}}",
		},
		{
			input: "  {{#some}}  \n  {{var}}\n  {{/some}}  \n",
		},
	}

	for i, tt := range tests {
		t.Run(strconv.Itoa(i+1), func(t *testing.T) {
			l := lexer.New("test.pstachio", tt.input)
			p := New(l)

			node, err := p.Parse()
			expectNode(t, node)
			expectNoError(t, err)
			// t.Logf(" *** input = %q", tt.input)
			// t.Logf(" *** output = %q", node)
		})
	}
}

func TestParser_Parse_Errors_NameErrors(t *testing.T) {
	tests := []struct {
		input string
		name  string
	}{
		{
			input: "{{#some.var}}{{/some.other.var}}",
			name:  "some.other.var",
		},
		{
			input: "{{^some.var}}{{/some.other.var}}",
			name:  "some.other.var",
		},
		{
			input: "{{#some.var}}{{^some.other.var}}{{/some.var}}",
			name:  "some.var",
		},
		{
			input: "{{#some.var}}{{^some.other.var}}{{/some.var}}{{/some.other.var}}",
			name:  "some.var",
		},
		{
			input: "{{^some.var}}{{#some.other.var}}{{/some.var}}",
			name:  "some.var",
		},
		{
			input: "{{^some.var}}{{#some.other.var}}{{/some.var}}{{/some.other.var}}",
			name:  "some.var",
		},
	}

	for i, tt := range tests {
		t.Run(strconv.Itoa(i+1), func(t *testing.T) {
			l := lexer.New("test.pstachio", tt.input)
			p := New(l)

			node, err := p.Parse()
			expectNoNode(t, node)
			expectNameError(t, err, tt.name)
		})
	}
}

func TestParser_Parse_Errors_TokenErrors(t *testing.T) {
	tests := []struct {
		input string
		token string
	}{
		{
			input: "{{",
			token: "EOF",
		},
		{
			input: "}}",
			token: "}}",
		},
		{
			input: "{{}}",
			token: "}}",
		},
		{
			input: "{{xxx}\n",
			token: "}",
		},
		{
			input: "{{xxx{{yyy}}}}",
			token: "{{",
		},
		{
			input: "{{@",
			token: "@",
		},
		{
			input: "{{xxx@",
			token: "@",
		},
		{
			input: "{{..}}",
			token: ".",
		},
		{
			input: "{{.xxx}}",
			token: "xxx",
		},
		{
			input: "{{xxx.}}",
			token: "}}",
		},
		{
			input: "{{xxx..xxx}}",
			token: ".",
		},
		{
			input: "{{! This is {{!a}} comment }}",
			token: "{{!",
		},
		{
			input: "{{! This is {{>a}} comment }}",
			token: "{{>",
		},
		{
			input: "{{! This is {{/a}} comment }}",
			token: "{{/",
		},
		{
			input: "{{! This is {{#a}} comment }}",
			token: "{{#",
		},
		{
			input: "{{! This is {{^a}} comment }}",
			token: "{{^",
		},
		{
			input: "{{! This is {{a}} comment }}",
			token: "{{",
		},
		{
			input: "{{#}}",
			token: "}}",
		},
		{
			input: "{{#some.var}}",
			token: "EOF",
		},
		{
			input: "{{^}}",
			token: "}}",
		},
		{
			input: "{{^some.var}}",
			token: "EOF",
		},
		{
			input: "{{/}}",
			token: "{{/",
		},
		{
			input: "{{/some.var}}",
			token: "{{/",
		},
		{
			input: "{{>}}",
			token: "}}",
		},
		{
			input: "{{> }}",
			token: "}}",
		},
		{
			input: "{{>\n}}",
			token: "}}",
		},
		{
			input: "{{>\t}}",
			token: "}}",
		},
	}

	for i, tt := range tests {
		t.Run(strconv.Itoa(i+1), func(t *testing.T) {
			l := lexer.New("test.pstachio", tt.input)
			p := New(l)

			node, err := p.Parse()
			expectNoNode(t, node)
			expectTokenError(t, err, tt.token)
		})
	}
}

func TestParser_ParseName(t *testing.T) {
	tests := []struct {
		name       string
		input      string
		wantedName []string
		wantedErr  bool
	}{
		{
			name:       "dot",
			input:      ".}}",
			wantedName: []string{},
			wantedErr:  false,
		},
		{
			name:  "name",
			input: "xxx}}",
			wantedName: []string{
				"xxx",
			},
			wantedErr: false,
		},
		{
			name:  "dotted name",
			input: "xxx.yyy}}",
			wantedName: []string{
				"xxx", "yyy",
			},
			wantedErr: false,
		},
		// Errors
		{
			name:       "empty",
			input:      "",
			wantedName: nil,
			wantedErr:  true,
		},
		{
			name:       "close",
			input:      "}}",
			wantedName: nil,
			wantedErr:  true,
		},
		{
			name:       "dot dot",
			input:      "..}}",
			wantedName: nil,
			wantedErr:  true,
		},
		{
			name:       "dot name",
			input:      ".xxx}}",
			wantedName: nil,
			wantedErr:  true,
		},
		{
			name:       "name dot",
			input:      "xxx.}}",
			wantedName: nil,
			wantedErr:  true,
		},
		{
			name:       "name dot dot name",
			input:      "xxx..xxx}}",
			wantedName: nil,
			wantedErr:  true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			l := lexer.New("test.pstachio", tt.input)
			p := New(l)

			gotName, gotErr := p.parseName()
			if gotName != nil && !(stringsEqual(gotName.names, tt.wantedName)) {
				t.Errorf("wanted names %v, got %v", tt.wantedName, gotName)
			}
			if (gotErr == nil) && tt.wantedErr {
				t.Errorf("wanted err %v, got %v", tt.wantedErr, gotErr)
			}
			if (gotErr != nil) && !tt.wantedErr {
				t.Errorf("wanted err %v, got %v", tt.wantedErr, gotErr)
			}
		})
	}
}

//

func expectNoNode(t *testing.T, node *TemplateNode) {
	t.Helper()
	if node != nil {
		t.Errorf("wanted nil, got %v", node)
	}
}

func expectNode(t *testing.T, node *TemplateNode) {
	t.Helper()
	if node == nil {
		t.Errorf("wanted node, got nil")
	}
}

func expectNoError(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Errorf("wanted nil, got %v", err)
	}
}

func expectNameError(t *testing.T, err error, expectedName string) {
	t.Helper()
	if err == nil {
		t.Errorf("wanted NameError, got nil")
		return
	}

	var nameErr NameError
	if !errors.As(err, &nameErr) {
		t.Errorf("wanted NameError, got %T: %v", err, err)
		return
	}

	if nameErr.Name() != expectedName {
		t.Errorf("wanted name %q, got %q", expectedName, nameErr.Name())
	}
}

func expectTokenError(t *testing.T, err error, expectedToken string) {
	t.Helper()
	if err == nil {
		t.Errorf("wanted TokenError, got nil")
		return
	}

	var tokenErr TokenError
	if !errors.As(err, &tokenErr) {
		t.Errorf("wanted TokenError, got %T: %v", err, err)
		return
	}

	if tokenErr.Token() != expectedToken {
		t.Errorf("wanted token %q, got %q", expectedToken, tokenErr.Token())
	}
}

func stringsEqual(a, b []string) bool {
	if a == nil && b == nil {
		return true
	}
	if a == nil || b == nil {
		return false
	}
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}
