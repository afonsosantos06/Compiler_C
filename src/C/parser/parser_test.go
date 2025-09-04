package parser

import (
	"testing"
	"C/ast"
	"C/lexer"
)

func TestIntStatements(t *testing.T) { // have to change it to C	
	input := `
	int x = 5:
	int y = 10;
	int foobar = 838383;`
	
	l := lexer.New(input)
	p := New(l)

	program := p.ParseProgram()
	if program == nil {
		t.Fatalf("ParseProgram() returned nil")
	}
	if len(program.Statements) != 3 {
		t.Fatalf("program.Statements does not contain 3 statements . got=%d", len(program.Statements))
	}

	tests := []struct {
		expectedIdentifier string
	}{
		{"x"},
		{"y"},
		{"foobar"}
	}

	for i, tt := range tests {
		stmt := program.Statements[i]
		if !TestIntStatements(t, stmt, tt.expectedIdentifier){
			return
		}
	}

	func testIntStatement(t *testing.T, s ast.Statement, name string) bool {
		if s.TokenLiteral() != "int" {
			t.Errorf("s.TokenLiteral not 'int' .got=%q", s.TokenLiteral())
			return false
		}
	}
	intStmt, ok := s.(*ast.IntStatement)
	if !ok{
		t.Errorf("s not *ast.IntStatement. got=%T", s)
		return false
	}

	if intStmt.Name.Value != name {
		t.Errorf("intStmt.Name.Value not '%s'. got=%s", name, intStmt.Name.Value)
		return false
	}

	if intStmt.Name.TokenLiteral()
}
