package lexer

import (
	"testing"
)

func TestLexer_NextToken(t *testing.T) {
	tests := []struct {
		name   string
		input  string
		wanted []Token
	}{
		{
			name:  "empty",
			input: "",
			wanted: []Token{
				{TokenType: EOF, Value: "", Position: Position{Row: 1, Col: 1}},
			},
		},
		{
			name:  "text",
			input: "Hello, World!",
			wanted: []Token{
				{TokenType: TEXT, Value: "Hello, World!", Position: Position{Row: 1, Col: 1}},
				{TokenType: EOF, Value: "", Position: Position{Row: 1, Col: 14}},
			},
		},
		{
			name:  "newline",
			input: "\r\nHello,\r\nWorld!\r\n",
			wanted: []Token{
				{TokenType: TEXT, Value: "\r\n", Position: Position{Row: 1, Col: 1}},
				{TokenType: TEXT, Value: "Hello,\r\n", Position: Position{Row: 2, Col: 1}},
				{TokenType: TEXT, Value: "World!\r\n", Position: Position{Row: 3, Col: 1}},
				{TokenType: EOF, Value: "", Position: Position{Row: 4, Col: 1}},
			},
		},
		{
			name:  "illegal",
			input: "}}",
			wanted: []Token{
				{TokenType: ILLEGAL, Value: "}}", Position: Position{Row: 1, Col: 1}},
				{TokenType: EOF, Value: "", Position: Position{Row: 1, Col: 3}},
			},
		},
		{
			name:  "all",
			input: "Hello, World!{{!{{>{{/{{#{{^{{",
			wanted: []Token{
				{TokenType: TEXT, Value: "Hello, World!", Position: Position{Row: 1, Col: 1}},
				{TokenType: OPEN_COMMENT, Value: "{{!", Position: Position{Row: 1, Col: 14}},
				{TokenType: OPEN_PARTIAL, Value: "{{>", Position: Position{Row: 1, Col: 17}},
				{TokenType: OPEN_SECTION_END, Value: "{{/", Position: Position{Row: 1, Col: 20}},
				{TokenType: OPEN_SECTION_START, Value: "{{#", Position: Position{Row: 1, Col: 23}},
				{TokenType: OPEN_SECTION_START_INVERTED, Value: "{{^", Position: Position{Row: 1, Col: 26}},
				{TokenType: OPEN_VAR, Value: "{{", Position: Position{Row: 1, Col: 29}},
				{TokenType: EOF, Value: "", Position: Position{Row: 1, Col: 31}},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			l := New("test.pstachio", tt.input)

			for i, wanted := range tt.wanted {
				got := l.NextToken()
				if got.TokenType != wanted.TokenType {
					t.Errorf("token %d: wanted token type %s, got %s", i, wanted.TokenType, got.TokenType)
				}
				if got.Value != wanted.Value {
					t.Errorf("token %d: wanted value %q, got %q", i, wanted.Value, got.Value)
				}
				if got.Position.Row != wanted.Position.Row {
					t.Errorf("token %d: wanted row %d, got %d", i, wanted.Position.Row, got.Position.Row)
				}
				if got.Position.Col != wanted.Position.Col {
					t.Errorf("token %d: wanted col %d, got %d", i, wanted.Position.Col, got.Position.Col)
				}
			}
		})
	}
}

func TestLexer_NextTokenInTagWithName(t *testing.T) {
	tests := []struct {
		name   string
		input  string
		wanted []Token
	}{
		{
			name:  "empty",
			input: "",
			wanted: []Token{
				{TokenType: ILLEGAL, Value: "", Position: Position{Row: 1, Col: 1}},
			},
		},
		{
			name:  "name",
			input: "HelloWorld",
			wanted: []Token{
				{TokenType: NAME, Value: "HelloWorld", Position: Position{Row: 1, Col: 1}},
				{TokenType: ILLEGAL, Value: "", Position: Position{Row: 1, Col: 11}},
			},
		},
		{
			name:  "dot",
			input: ".",
			wanted: []Token{
				{TokenType: DOT, Value: ".", Position: Position{Row: 1, Col: 1}},
				{TokenType: ILLEGAL, Value: "", Position: Position{Row: 1, Col: 2}},
			},
		},
		{
			name:  "illegal",
			input: "{",
			wanted: []Token{
				{TokenType: ILLEGAL, Value: "{", Position: Position{Row: 1, Col: 1}},
			},
		},
		{
			name:  "all",
			input: "HelloWorld.}}",
			wanted: []Token{
				{TokenType: NAME, Value: "HelloWorld", Position: Position{Row: 1, Col: 1}},
				{TokenType: DOT, Value: ".", Position: Position{Row: 1, Col: 11}},
				{TokenType: CLOSE, Value: "}}", Position: Position{Row: 1, Col: 12}},
				{TokenType: ILLEGAL, Value: "", Position: Position{Row: 1, Col: 14}},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			l := New("test.pstachio", tt.input)

			for i, wanted := range tt.wanted {
				got := l.NextTokenInTagWithName()
				if got.TokenType != wanted.TokenType {
					t.Errorf("token %d: wanted token type %s, got %s", i, wanted.TokenType, got.TokenType)
				}
				if got.Value != wanted.Value {
					t.Errorf("token %d: wanted value %q, got %q", i, wanted.Value, got.Value)
				}
				if got.Position.Row != wanted.Position.Row {
					t.Errorf("token %d: wanted row %d, got %d", i, wanted.Position.Row, got.Position.Row)
				}
				if got.Position.Col != wanted.Position.Col {
					t.Errorf("token %d: wanted col %d, got %d", i, wanted.Position.Col, got.Position.Col)
				}
			}
		})
	}
}

func TestLexer_NextTokenInTagWithText(t *testing.T) {
	tests := []struct {
		name   string
		input  string
		wanted []Token
	}{
		{
			name:  "empty",
			input: "",
			wanted: []Token{
				{TokenType: ILLEGAL, Value: "", Position: Position{Row: 1, Col: 1}},
			},
		},
		{
			name:  "text",
			input: "Hello, World!",
			wanted: []Token{
				{TokenType: TEXT, Value: "Hello, World!", Position: Position{Row: 1, Col: 1}},
				{TokenType: ILLEGAL, Value: "", Position: Position{Row: 1, Col: 14}},
			},
		},
		{
			name:  "illegal.1",
			input: "{{!",
			wanted: []Token{
				{TokenType: ILLEGAL, Value: "{{!", Position: Position{Row: 1, Col: 1}},
			},
		},
		{
			name:  "illegal.2",
			input: "{{>",
			wanted: []Token{
				{TokenType: ILLEGAL, Value: "{{>", Position: Position{Row: 1, Col: 1}},
			},
		},
		{
			name:  "illegal.3",
			input: "{{/",
			wanted: []Token{
				{TokenType: ILLEGAL, Value: "{{/", Position: Position{Row: 1, Col: 1}},
			},
		},
		{
			name:  "illegal.4",
			input: "{{#",
			wanted: []Token{
				{TokenType: ILLEGAL, Value: "{{#", Position: Position{Row: 1, Col: 1}},
			},
		},
		{
			name:  "illegal.5",
			input: "{{^",
			wanted: []Token{
				{TokenType: ILLEGAL, Value: "{{^", Position: Position{Row: 1, Col: 1}},
			},
		},
		{
			name:  "illegal.6",
			input: "{{",
			wanted: []Token{
				{TokenType: ILLEGAL, Value: "{{", Position: Position{Row: 1, Col: 1}},
			},
		},
		{
			name:  "all",
			input: "Hello, World!}}",
			wanted: []Token{
				{TokenType: TEXT, Value: "Hello, World!", Position: Position{Row: 1, Col: 1}},
				{TokenType: CLOSE, Value: "}}", Position: Position{Row: 1, Col: 14}},
				{TokenType: ILLEGAL, Value: "", Position: Position{Row: 1, Col: 16}},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			l := New("test.pstachio", tt.input)

			for i, wanted := range tt.wanted {
				got := l.NextTokenInTagWithText()
				if got.TokenType != wanted.TokenType {
					t.Errorf("token %d: wanted token type %s, got %s", i, wanted.TokenType, got.TokenType)
				}
				if got.Value != wanted.Value {
					t.Errorf("token %d: wanted value %q, got %q", i, wanted.Value, got.Value)
				}
				if got.Position.Row != wanted.Position.Row {
					t.Errorf("token %d: wanted row %d, got %d", i, wanted.Position.Row, got.Position.Row)
				}
				if got.Position.Col != wanted.Position.Col {
					t.Errorf("token %d: wanted col %d, got %d", i, wanted.Position.Col, got.Position.Col)
				}
			}
		})
	}
}

func TestLexer_NextTokenInTagWithTextOrVar(t *testing.T) {
	tests := []struct {
		name   string
		input  string
		wanted []Token
	}{
		{
			name:  "empty",
			input: "",
			wanted: []Token{
				{TokenType: ILLEGAL, Value: "", Position: Position{Row: 1, Col: 1}},
			},
		},
		{
			name:  "text",
			input: "Hello, World!",
			wanted: []Token{
				{TokenType: TEXT, Value: "Hello, World!", Position: Position{Row: 1, Col: 1}},
				{TokenType: ILLEGAL, Value: "", Position: Position{Row: 1, Col: 14}},
			},
		},
		{
			name:  "illegal.1",
			input: "{{!",
			wanted: []Token{
				{TokenType: ILLEGAL, Value: "{{!", Position: Position{Row: 1, Col: 1}},
			},
		},
		{
			name:  "illegal.2",
			input: "{{>",
			wanted: []Token{
				{TokenType: ILLEGAL, Value: "{{>", Position: Position{Row: 1, Col: 1}},
			},
		},
		{
			name:  "illegal.3",
			input: "{{/",
			wanted: []Token{
				{TokenType: ILLEGAL, Value: "{{/", Position: Position{Row: 1, Col: 1}},
			},
		},
		{
			name:  "illegal.4",
			input: "{{#",
			wanted: []Token{
				{TokenType: ILLEGAL, Value: "{{#", Position: Position{Row: 1, Col: 1}},
			},
		},
		{
			name:  "illegal.5",
			input: "{{^",
			wanted: []Token{
				{TokenType: ILLEGAL, Value: "{{^", Position: Position{Row: 1, Col: 1}},
			},
		},
		{
			name:  "all",
			input: "Hello, World!}}{{",
			wanted: []Token{
				{TokenType: TEXT, Value: "Hello, World!", Position: Position{Row: 1, Col: 1}},
				{TokenType: CLOSE, Value: "}}", Position: Position{Row: 1, Col: 14}},
				{TokenType: OPEN_VAR, Value: "{{", Position: Position{Row: 1, Col: 16}},
				{TokenType: ILLEGAL, Value: "", Position: Position{Row: 1, Col: 18}},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			l := New("test.pstachio", tt.input)

			for i, wanted := range tt.wanted {
				got := l.NextTokenInTagWithTextOrVar()
				if got.TokenType != wanted.TokenType {
					t.Errorf("token %d: wanted token type %s, got %s", i, wanted.TokenType, got.TokenType)
				}
				if got.Value != wanted.Value {
					t.Errorf("token %d: wanted value %q, got %q", i, wanted.Value, got.Value)
				}
				if got.Position.Row != wanted.Position.Row {
					t.Errorf("token %d: wanted row %d, got %d", i, wanted.Position.Row, got.Position.Row)
				}
				if got.Position.Col != wanted.Position.Col {
					t.Errorf("token %d: wanted col %d, got %d", i, wanted.Position.Col, got.Position.Col)
				}
			}
		})
	}
}

func TestLexer_ReadUntil1(t *testing.T) {
	tests := []struct {
		name        string
		input       string
		wantedToken Token
		wantedBool  bool
	}{
		{
			name:       "empty",
			input:      "",
			wantedBool: false,
		},
		{
			name:  "whitespace",
			input: " ",
			wantedToken: Token{
				TokenType: TEXT,
				Value:     " ",
				Position:  Position{Row: 1, Col: 1},
			},
			wantedBool: true,
		},
		{
			name:  "newline",
			input: "\n",
			wantedToken: Token{
				TokenType: TEXT,
				Value:     "\n",
				Position:  Position{Row: 1, Col: 1},
			},
			wantedBool: true,
		},
		{
			name:  "text",
			input: "xxx",
			wantedToken: Token{
				TokenType: TEXT,
				Value:     "xxx",
				Position:  Position{Row: 1, Col: 1},
			},
			wantedBool: true,
		},
		{
			name:  "text with close",
			input: "xxx}}",
			wantedToken: Token{
				TokenType: TEXT,
				Value:     "xxx",
				Position:  Position{Row: 1, Col: 1},
			},
			wantedBool: true,
		},
		{
			name:       "close",
			input:      "}}",
			wantedBool: false,
		},
		{
			name:  "text with open",
			input: "xxx{{",
			wantedToken: Token{
				TokenType: TEXT,
				Value:     "xxx",
				Position:  Position{Row: 1, Col: 1},
			},
			wantedBool: true,
		},
		{
			name:       "open",
			input:      "{{",
			wantedBool: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			l := New("test.pstachio", tt.input)

			wantedToken, wantedBool := tt.wantedToken, tt.wantedBool
			gotToken, gotBool := l.readUntil1(TEXT, []string{"}}", "{{"})
			if gotToken.TokenType != wantedToken.TokenType {
				t.Errorf("wanted token type %s, got %s", wantedToken.TokenType, gotToken.TokenType)
			}
			if gotToken.Value != wantedToken.Value {
				t.Errorf("wanted value %q, got %q", wantedToken.Value, gotToken.Value)
			}
			if gotToken.Position.Row != wantedToken.Position.Row {
				t.Errorf("wanted row %d, got %d", wantedToken.Position.Row, gotToken.Position.Row)
			}
			if gotToken.Position.Col != wantedToken.Position.Col {
				t.Errorf("wanted col %d, got %d", wantedToken.Position.Col, gotToken.Position.Col)
			}
			if gotBool != wantedBool {
				t.Errorf("wanted %v, got %v", wantedBool, gotBool)
			}
		})
	}
}

func TestLexer_ReadUntil2(t *testing.T) {
	tests := []struct {
		name        string
		input       string
		wantedToken Token
		wantedBool  bool
	}{
		{
			name:       "empty",
			input:      "",
			wantedBool: false,
		},
		{
			name:  "whitespace",
			input: " ",
			wantedToken: Token{
				TokenType: TEXT,
				Value:     " ",
				Position:  Position{Row: 1, Col: 1},
			},
			wantedBool: true,
		},
		{
			name:  "newline",
			input: "\n",
			wantedToken: Token{
				TokenType: TEXT,
				Value:     "\n",
				Position:  Position{Row: 1, Col: 1},
			},
			wantedBool: true,
		},
		{
			name:  "text",
			input: "xxx",
			wantedToken: Token{
				TokenType: TEXT,
				Value:     "xxx",
				Position:  Position{Row: 1, Col: 1},
			},
			wantedBool: true,
		},
		{
			name:  "text with newline",
			input: "xxx\nxxx",
			wantedToken: Token{
				TokenType: TEXT,
				Value:     "xxx\n",
				Position:  Position{Row: 1, Col: 1},
			},
			wantedBool: true,
		},
		{
			name:  "newline",
			input: "\nxxx",
			wantedToken: Token{
				TokenType: TEXT,
				Value:     "\n",
				Position:  Position{Row: 1, Col: 1},
			},
			wantedBool: true,
		},
		{
			name:  "text with open",
			input: "xxx{{",
			wantedToken: Token{
				TokenType: TEXT,
				Value:     "xxx",
				Position:  Position{Row: 1, Col: 1},
			},
			wantedBool: true,
		},
		{
			name:       "open",
			input:      "{{",
			wantedBool: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			l := New("test.pstachio", tt.input)

			wantedToken, wantedBool := tt.wantedToken, tt.wantedBool
			gotToken, gotBool := l.readUntil2(TEXT, []string{"\n"}, []string{"{{"})
			if gotToken.TokenType != wantedToken.TokenType {
				t.Errorf("wanted token type %s, got %s", wantedToken.TokenType, gotToken.TokenType)
			}
			if gotToken.Value != wantedToken.Value {
				t.Errorf("wanted value %q, got %q", wantedToken.Value, gotToken.Value)
			}
			if gotToken.Position.Row != wantedToken.Position.Row {
				t.Errorf("wanted row %d, got %d", wantedToken.Position.Row, gotToken.Position.Row)
			}
			if gotToken.Position.Col != wantedToken.Position.Col {
				t.Errorf("wanted col %d, got %d", wantedToken.Position.Col, gotToken.Position.Col)
			}
			if gotBool != wantedBool {
				t.Errorf("wanted %v, got %v", wantedBool, gotBool)
			}
		})
	}
}

func TestLexer_ReadWhile1(t *testing.T) {
	tests := []struct {
		name        string
		input       string
		wantedToken Token
		wantedBool  bool
	}{
		{
			name:       "empty",
			input:      "",
			wantedBool: false,
		},
		{
			name:  "whitespace",
			input: " ",
			wantedToken: Token{
				TokenType: WHITESPACE,
				Value:     " ",
				Position:  Position{Row: 1, Col: 1},
			},
			wantedBool: true,
		},
		{
			name:  "newline",
			input: "\n",
			wantedToken: Token{
				TokenType: WHITESPACE,
				Value:     "\n",
				Position:  Position{Row: 1, Col: 1},
			},
			wantedBool: true,
		},
		{
			name:       "name",
			input:      "xxx",
			wantedBool: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			l := New("test.pstachio", tt.input)

			wantedToken, wantedBool := tt.wantedToken, tt.wantedBool
			gotToken, gotBool := l.readWhile1(WHITESPACE, whitespace)
			if gotToken.TokenType != wantedToken.TokenType {
				t.Errorf("wanted token type %s, got %s", wantedToken.TokenType, gotToken.TokenType)
			}
			if gotToken.Value != wantedToken.Value {
				t.Errorf("wanted value %q, got %q", wantedToken.Value, gotToken.Value)
			}
			if gotToken.Position.Row != wantedToken.Position.Row {
				t.Errorf("wanted row %d, got %d", wantedToken.Position.Row, gotToken.Position.Row)
			}
			if gotToken.Position.Col != wantedToken.Position.Col {
				t.Errorf("wanted col %d, got %d", wantedToken.Position.Col, gotToken.Position.Col)
			}
			if gotBool != wantedBool {
				t.Errorf("wanted %v, got %v", wantedBool, gotBool)
			}
		})
	}
}

func TestLexer_ReadWhile2(t *testing.T) {
	tests := []struct {
		name        string
		input       string
		wantedToken Token
		wantedBool  bool
	}{
		{
			name:       "empty",
			input:      "",
			wantedBool: false,
		},
		{
			name:       "whitespace",
			input:      " ",
			wantedBool: false,
		},
		{
			name:       "newline",
			input:      "\n",
			wantedBool: false,
		},
		{
			name:  "name",
			input: "xxx",
			wantedToken: Token{
				TokenType: NAME,
				Value:     "xxx",
				Position:  Position{Row: 1, Col: 1},
			},
			wantedBool: true,
		},
		{
			name:  "name with close",
			input: "xxx}}",
			wantedToken: Token{
				TokenType: NAME,
				Value:     "xxx",
				Position:  Position{Row: 1, Col: 1},
			},
			wantedBool: true,
		},
		{
			name:       "close",
			input:      "}}",
			wantedBool: false,
		},
		{
			name:  "name with illegal",
			input: "xxx%%",
			wantedToken: Token{
				TokenType: NAME,
				Value:     "xxx",
				Position:  Position{Row: 1, Col: 1},
			},
			wantedBool: true,
		},
		{
			name:       "illegal",
			input:      "%%",
			wantedBool: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			l := New("test.pstachio", tt.input)

			wantedToken, wantedBool := tt.wantedToken, tt.wantedBool
			gotToken, gotBool := l.readWhile2(NAME, name_first, name_rest)
			if gotToken.TokenType != wantedToken.TokenType {
				t.Errorf("wanted token type %s, got %s", wantedToken.TokenType, gotToken.TokenType)
			}
			if gotToken.Value != wantedToken.Value {
				t.Errorf("wanted value %q, got %q", wantedToken.Value, gotToken.Value)
			}
			if gotToken.Position.Row != wantedToken.Position.Row {
				t.Errorf("wanted row %d, got %d", wantedToken.Position.Row, gotToken.Position.Row)
			}
			if gotToken.Position.Col != wantedToken.Position.Col {
				t.Errorf("wanted col %d, got %d", wantedToken.Position.Col, gotToken.Position.Col)
			}
			if gotBool != wantedBool {
				t.Errorf("wanted %v, got %v", wantedBool, gotBool)
			}
		})
	}
}
