package ast

import "go-interpreter/token"

type Node interface {
	TokenLiteral() string
}

type Statement interface {
	Node
	statementNode()
}

type Expression interface {
	Node
	expressionNode()
}

//////////////////////////////
/* The Program struct */
//////////////////////////////

type Program struct {
	Statements []Statement
}

func (p *Program) TokenLiteral() string {
	if len(p.Statements) > 0 {
		return p.Statements[0].TokenLiteral()
	} else {
		return ""
	}
}

//////////////////////////////
/* The LetStatement struct */
//////////////////////////////

type LetStatement struct {
	Token token.Token // the 'let' token
	Name  *Identifier // the 'x'
	Value Expression  // the '5'
} // note that we don't need '=' as this is implied by the nature of a let statement

func (ls *LetStatement) statementNode()       {}
func (ls *LetStatement) TokenLiteral() string { return ls.Token.Literal }

//////////////////////////////
/* The Identifier struct */
//////////////////////////////

type Identifier struct {
	Token token.Token // the 'IDENT' token
	Value string      // the string "x"
}

func (i *Identifier) expressionNode()      {}
func (i *Identifier) TokenLiteral() string { return i.Token.Literal }
