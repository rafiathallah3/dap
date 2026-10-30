package common

import (
	"dap/internal/lexer"
	"dap/tools"
	"fmt"
)

// PrintValueAST ngasilin representasi string dari node AST buat kebutuhan debug.
func PrintValueAST(n Expr) string {
	switch n := n.(type) {
	case NumberNode:
		return n.Token.Value
	case StringNode:
		return n.Token.Value
	case ListNode:
		hasil := "["
		for _, v := range n.ElementNode {
			hasil += PrintValueAST(v)
		}
		return hasil + "]"
	case NullNode:
		return "NULL"
	case BinOpNode:
		return fmt.Sprintf("(%v, %s, %v)", PrintValueAST(n.Left), n.Operator.Value, PrintValueAST(n.Right))
	case UnaryOpNode:
		return fmt.Sprintf("(%s, %s)", n.Operator.Value, PrintValueAST(n.Node))
	case VarAssignNode:
		return fmt.Sprintf("%s = %s", n.VarName.Value, PrintValueAST(n.ValueNode))
	case VarAccessNode:
		return n.VarNameTok.Value
	case IfNode:
		if len(n.Cases) > 0 {
			return fmt.Sprintf("IF %s THEN %s", PrintValueAST(n.Cases[0].Kondisi), PrintValueAST(n.Cases[0].Isi))
		}
		return "IF"
	case ForNode:
		switch n.StepValueNode.(type) {
		case NullNode:
			return fmt.Sprintf("FOR %s TO %s DO %s", PrintValueAST(n.StartValueNode), PrintValueAST(n.EndValueNode), PrintValueAST(n.BodyNode))
		}
		return fmt.Sprintf("FOR %s TO %s STEP %s DO %s", PrintValueAST(n.StartValueNode), PrintValueAST(n.EndValueNode), PrintValueAST(n.StepValueNode), PrintValueAST(n.BodyNode))
	case WhileNode:
		return fmt.Sprintf("WHILE %s DO %s", PrintValueAST(n.KondisiNode), PrintValueAST(n.BodyNode))
	case RepeatNode:
		return fmt.Sprintf("REPEAT %s UNTIL %s", PrintValueAST(n.BodyNode), PrintValueAST(n.KondisiNode))
	case ArrayTypeNode:
		return fmt.Sprintf("ARRAY[%s..%s] OF %s", PrintValueAST(n.StartNode), PrintValueAST(n.EndNode), PrintValueAST(n.OfType))
	case ArrayIndexNode:
		return fmt.Sprintf("%s[%s]", PrintValueAST(n.Left), PrintValueAST(n.Index))
	case ArrayAssignNode:
		return fmt.Sprintf("%s <- %s", PrintValueAST(n.ArrayAccess), PrintValueAST(n.ValueNode))
	case MemberAccessNode:
		return fmt.Sprintf("%s.%s", PrintValueAST(n.Object), n.MemberTok.Value)
	case MemberAssignNode:
		return fmt.Sprintf("%s <- %s", PrintValueAST(n.MemberAccess), PrintValueAST(n.ValueNode))
	case TypeAliasNode:
		return fmt.Sprintf("TYPE %s: %s", n.AliasName.Value, PrintValueAST(n.TargetType))
	case StructTypeNode:
		return fmt.Sprintf("TYPE %s < STRUCT >", n.StructName.Value)
	case PointerTypeNode:
		return fmt.Sprintf("pointer to %s", PrintValueAST(n.TargetType))
	case PointerMemberAccessNode:
		return fmt.Sprintf("%s->%s", PrintValueAST(n.Object), n.MemberTok.Value)
	case PointerMemberAssignNode:
		return fmt.Sprintf("%s <- %s", PrintValueAST(n.PointerAccess), PrintValueAST(n.ValueNode))
	case DerefNode:
		return fmt.Sprintf("*(%s)", PrintValueAST(n.PointerExpr))
	case DerefAssignNode:
		return fmt.Sprintf("%s <- %s", PrintValueAST(n.DerefNode), PrintValueAST(n.ValueNode))
	case AddressOfNode:
		return fmt.Sprintf("&(%s)", PrintValueAST(n.TargetExpr))
	case CallNode:
		hasil := PrintValueAST(n.NodeToCall) + "("
		for i, v := range n.ArgNodes {
			hasil += PrintValueAST(v)
			if i < len(n.ArgNodes)-1 {
				hasil += ", "
			}
		}
		return hasil + ")"
	case FuncNode:
		name := "<anonymous>"
		if n.VarNameTok != nil {
			name = n.VarNameTok.Value
		}
		return fmt.Sprintf("FUNCTION %s", name)
	case DependNode:
		return "DEPEND ON"
	case *ParseResult:
		return PrintValueAST(n.Node)
	}

	return ""
}

type TypeAliasNode struct {
	AliasName  lexer.Token
	TargetType Expr
	Pos_Start  *tools.Position
	Pos_End    *tools.Position
}

func (n TypeAliasNode) expr()                        {}
func (n TypeAliasNode) Print() string                { return PrintValueAST(n) }
func (n TypeAliasNode) Name() string                 { return "TypeAliasNode" }
func (n TypeAliasNode) GetPosStart() *tools.Position { return n.Pos_Start }
func (n TypeAliasNode) GetPosEnd() *tools.Position   { return n.Pos_End }

type StructTypeNode struct {
	StructName lexer.Token
	Fields     []VarAssignNode
	Pos_Start  *tools.Position
	Pos_End    *tools.Position
}

func (n StructTypeNode) expr()                        {}
func (n StructTypeNode) Print() string                { return PrintValueAST(n) }
func (n StructTypeNode) Name() string                 { return "StructTypeNode" }
func (n StructTypeNode) GetPosStart() *tools.Position { return n.Pos_Start }
func (n StructTypeNode) GetPosEnd() *tools.Position   { return n.Pos_End }

type MemberAccessNode struct {
	Object    Expr
	MemberTok lexer.Token
	Pos_Start *tools.Position
	Pos_End   *tools.Position
}

func (n MemberAccessNode) expr()                        {}
func (n MemberAccessNode) Print() string                { return PrintValueAST(n) }
func (n MemberAccessNode) Name() string                 { return "MemberAccessNode" }
func (n MemberAccessNode) GetPosStart() *tools.Position { return n.Pos_Start }
func (n MemberAccessNode) GetPosEnd() *tools.Position   { return n.Pos_End }

type MemberAssignNode struct {
	MemberAccess MemberAccessNode
	ValueNode    Expr
	Pos_Start    *tools.Position
	Pos_End      *tools.Position
}

func (n MemberAssignNode) expr()                        {}
func (n MemberAssignNode) Print() string                { return PrintValueAST(n) }
func (n MemberAssignNode) Name() string                 { return "MemberAssignNode" }
func (n MemberAssignNode) GetPosStart() *tools.Position { return n.Pos_Start }
func (n MemberAssignNode) GetPosEnd() *tools.Position   { return n.Pos_End }

type PointerTypeNode struct {
	TargetType Expr
	Pos_Start  *tools.Position
	Pos_End    *tools.Position
}

func (n PointerTypeNode) expr()                        {}
func (n PointerTypeNode) Print() string                { return PrintValueAST(n) }
func (n PointerTypeNode) Name() string                 { return "PointerTypeNode" }
func (n PointerTypeNode) GetPosStart() *tools.Position { return n.Pos_Start }
func (n PointerTypeNode) GetPosEnd() *tools.Position   { return n.Pos_End }

type PointerMemberAccessNode struct {
	Object    Expr
	MemberTok lexer.Token
	Pos_Start *tools.Position
	Pos_End   *tools.Position
}

func (n PointerMemberAccessNode) expr()                        {}
func (n PointerMemberAccessNode) Print() string                { return PrintValueAST(n) }
func (n PointerMemberAccessNode) Name() string                 { return "PointerMemberAccessNode" }
func (n PointerMemberAccessNode) GetPosStart() *tools.Position { return n.Pos_Start }
func (n PointerMemberAccessNode) GetPosEnd() *tools.Position   { return n.Pos_End }

type PointerMemberAssignNode struct {
	PointerAccess PointerMemberAccessNode
	ValueNode     Expr
	Pos_Start     *tools.Position
	Pos_End       *tools.Position
}

func (n PointerMemberAssignNode) expr()                        {}
func (n PointerMemberAssignNode) Print() string                { return PrintValueAST(n) }
func (n PointerMemberAssignNode) Name() string                 { return "PointerMemberAssignNode" }
func (n PointerMemberAssignNode) GetPosStart() *tools.Position { return n.Pos_Start }
func (n PointerMemberAssignNode) GetPosEnd() *tools.Position   { return n.Pos_End }

type DerefNode struct {
	PointerExpr Expr
	Pos_Start   *tools.Position
	Pos_End     *tools.Position
}

func (n DerefNode) expr()                        {}
func (n DerefNode) Print() string                { return PrintValueAST(n) }
func (n DerefNode) Name() string                 { return "DerefNode" }
func (n DerefNode) GetPosStart() *tools.Position { return n.Pos_Start }
func (n DerefNode) GetPosEnd() *tools.Position   { return n.Pos_End }

type DerefAssignNode struct {
	DerefNode DerefNode
	ValueNode Expr
	Pos_Start *tools.Position
	Pos_End   *tools.Position
}

func (n DerefAssignNode) expr()                        {}
func (n DerefAssignNode) Print() string                { return PrintValueAST(n) }
func (n DerefAssignNode) Name() string                 { return "DerefAssignNode" }
func (n DerefAssignNode) GetPosStart() *tools.Position { return n.Pos_Start }
func (n DerefAssignNode) GetPosEnd() *tools.Position   { return n.Pos_End }

type AddressOfNode struct {
	TargetExpr Expr
	Pos_Start  *tools.Position
	Pos_End    *tools.Position
}

func (n AddressOfNode) expr()                        {}
func (n AddressOfNode) Print() string                { return PrintValueAST(n) }
func (n AddressOfNode) Name() string                 { return "AddressOfNode" }
func (n AddressOfNode) GetPosStart() *tools.Position { return n.Pos_Start }
func (n AddressOfNode) GetPosEnd() *tools.Position   { return n.Pos_End }

type NumberNode struct {
	Token     lexer.Token
	Pos_Start *tools.Position
	Pos_End   *tools.Position
}

func (n NumberNode) expr()                        {}
func (n NumberNode) Print() string                { return PrintValueAST(n) }
func (n NumberNode) Name() string                 { return "NumberNode" }
func (n NumberNode) GetPosStart() *tools.Position { return n.Pos_Start }
func (n NumberNode) GetPosEnd() *tools.Position   { return n.Pos_End }

type StringNode struct {
	Token     lexer.Token
	Pos_Start *tools.Position
	Pos_End   *tools.Position
}

func (n StringNode) expr()                        {}
func (n StringNode) Print() string                { return PrintValueAST(n) }
func (n StringNode) Name() string                 { return "StringNode" }
func (n StringNode) GetPosStart() *tools.Position { return n.Pos_Start }
func (n StringNode) GetPosEnd() *tools.Position   { return n.Pos_End }

type ListNode struct {
	ElementNode []Expr
	Pos_Start   *tools.Position
	Pos_End     *tools.Position
}

func (n ListNode) expr()                        {}
func (n ListNode) Print() string                { return PrintValueAST(n) }
func (n ListNode) Name() string                 { return "ListNode" }
func (n ListNode) GetPosStart() *tools.Position { return n.Pos_Start }
func (n ListNode) GetPosEnd() *tools.Position   { return n.Pos_End }

type NullNode struct {
	Token     any
	Pos_Start *tools.Position
	Pos_End   *tools.Position
}

func (n NullNode) expr()                        {}
func (n NullNode) Print() string                { return PrintValueAST(n) }
func (n NullNode) Name() string                 { return "NullNode" }
func (n NullNode) GetPosStart() *tools.Position { return n.Pos_Start }
func (n NullNode) GetPosEnd() *tools.Position   { return n.Pos_End }

type BinOpNode struct {
	Operator  lexer.Token
	Left      Expr
	Right     Expr
	Pos_Start *tools.Position
	Pos_End   *tools.Position
}

func (n BinOpNode) expr()                        {}
func (n BinOpNode) Print() string                { return PrintValueAST(n) }
func (n BinOpNode) Name() string                 { return "BinOpNode" }
func (n BinOpNode) GetPosStart() *tools.Position { return n.Pos_Start }
func (n BinOpNode) GetPosEnd() *tools.Position   { return n.Pos_End }

type UnaryOpNode struct {
	Operator  lexer.Token
	Node      Expr
	Pos_Start *tools.Position
	Pos_End   *tools.Position
}

func (n UnaryOpNode) expr()                        {}
func (n UnaryOpNode) Print() string                { return PrintValueAST(n) }
func (n UnaryOpNode) Name() string                 { return "UnaryOpNode" }
func (n UnaryOpNode) GetPosStart() *tools.Position { return n.Pos_Start }
func (n UnaryOpNode) GetPosEnd() *tools.Position   { return n.Pos_End }

type VarAssignNode struct {
	VarName         lexer.Token
	ValueNode       Expr
	TypeNode        Expr
	ApakahConst     bool
	ApakahDeklarasi bool
	Pos_Start       *tools.Position
	Pos_end         *tools.Position
}

func (n VarAssignNode) expr() {}
func (n VarAssignNode) Print() string {
	return PrintValueAST(n)
}
func (n VarAssignNode) Name() string {
	if n.ApakahDeklarasi || n.ApakahConst {
		return "VarDeclNode"
	}
	return "VarAssignNode"
}
func (n VarAssignNode) GetPosStart() *tools.Position {
	return n.Pos_Start
}
func (n VarAssignNode) GetPosEnd() *tools.Position {
	return n.Pos_end
}

type VarAccessNode struct {
	VarNameTok lexer.Token
	Pos_Start  *tools.Position
	Pos_end    *tools.Position
}

func (n VarAccessNode) expr()                        {}
func (n VarAccessNode) Print() string                { return PrintValueAST(n) }
func (n VarAccessNode) Name() string                 { return "VarAccessToken" }
func (n VarAccessNode) GetPosStart() *tools.Position { return n.Pos_Start }
func (n VarAccessNode) GetPosEnd() *tools.Position   { return n.Pos_end }

type IfCase struct {
	ElseCase
	Kondisi Expr
}

type ElseCase struct {
	Isi              Expr
	ShouldReturnNull bool
}

func (n ElseCase) expr()                        {}
func (n ElseCase) Print() string                { return PrintValueAST(n) }
func (n ElseCase) Name() string                 { return "ElseCase" }
func (n ElseCase) GetPosStart() *tools.Position { return n.Isi.GetPosStart() }
func (n ElseCase) GetPosEnd() *tools.Position   { return n.Isi.GetPosEnd() }

type IfNode struct {
	Cases     []IfCase
	Else_case *ElseCase
	Pos_Start *tools.Position
	Pos_end   *tools.Position
}

func (n IfNode) expr()         {}
func (n IfNode) Print() string { return PrintValueAST(n) }
func (n IfNode) Name() string  { return "IfNode" }
func (n IfNode) GetPosStart() *tools.Position {
	if len(n.Cases) > 0 {
		return n.Cases[0].Isi.GetPosStart()
	}
	return nil
}
func (n IfNode) GetPosEnd() *tools.Position {
	if n.Else_case != nil && n.Else_case.Isi != nil {
		return n.Else_case.Isi.GetPosEnd()
	}
	if len(n.Cases) > 0 {
		return n.Cases[len(n.Cases)-1].Isi.GetPosEnd()
	}
	return nil
}

type ForNode struct {
	VarNameTok       lexer.Token
	StartValueNode   Expr
	EndValueNode     Expr
	StepValueNode    Expr
	BodyNode         Expr
	ShouldReturnNull bool
	IsDown           bool
	Pos_Start        *tools.Position
	Pos_end          *tools.Position
}

func (n ForNode) expr()                        {}
func (n ForNode) Print() string                { return PrintValueAST(n) }
func (n ForNode) Name() string                 { return "ForNode" }
func (n ForNode) GetPosStart() *tools.Position { return n.Pos_Start }
func (n ForNode) GetPosEnd() *tools.Position   { return n.Pos_end }

type WhileNode struct {
	KondisiNode      Expr
	BodyNode         Expr
	ShouldReturnNull bool
	Pos_Start        *tools.Position
	Pos_end          *tools.Position
}

func (n WhileNode) expr()                        {}
func (n WhileNode) Print() string                { return PrintValueAST(n) }
func (n WhileNode) Name() string                 { return "WhileNode" }
func (n WhileNode) GetPosStart() *tools.Position { return n.Pos_Start }
func (n WhileNode) GetPosEnd() *tools.Position   { return n.Pos_end }

type RepeatNode struct {
	KondisiNode      Expr
	BodyNode         Expr
	ShouldReturnNull bool
	Pos_Start        *tools.Position
	Pos_end          *tools.Position
}

func (n RepeatNode) expr()                        {}
func (n RepeatNode) Print() string                { return PrintValueAST(n) }
func (n RepeatNode) Name() string                 { return "RepeatNode" }
func (n RepeatNode) GetPosStart() *tools.Position { return n.Pos_Start }
func (n RepeatNode) GetPosEnd() *tools.Position   { return n.Pos_end }

type FuncNode struct {
	VarNameTok       *lexer.Token
	ArgNameToks      []lexer.Token
	ArgModifiers     []string
	ArgTypes         []Expr
	ReturnType       Expr
	IsProcedure      bool
	BodyNode         Expr
	ShouldAutoReturn bool
	Pos_Start        *tools.Position
	Pos_end          *tools.Position
}

func (n FuncNode) expr()         {}
func (n FuncNode) Print() string { return PrintValueAST(n) }
func (n FuncNode) Name() string  { return "FuncNode" }
func (n FuncNode) GetPosStart() *tools.Position {
	if n.VarNameTok != nil {
		return n.VarNameTok.Pos_Start
	}
	if len(n.ArgNameToks) > 0 {
		return n.ArgNameToks[0].Pos_Start
	}
	return n.BodyNode.GetPosStart()
}
func (n FuncNode) GetPosEnd() *tools.Position {
	return n.BodyNode.GetPosEnd()
}

type CallNode struct {
	NodeToCall Expr
	ArgNodes   []Expr
	Pos_Start  *tools.Position
	Pos_end    *tools.Position
}

func (n CallNode) expr()         {}
func (n CallNode) Print() string { return PrintValueAST(n) }
func (n CallNode) Name() string  { return "CallNode" }
func (n CallNode) GetPosStart() *tools.Position {
	return n.NodeToCall.GetPosStart()
}
func (n CallNode) GetPosEnd() *tools.Position {
	if len(n.ArgNodes) > 0 {
		return n.ArgNodes[len(n.ArgNodes)-1].GetPosEnd()
	}
	return n.NodeToCall.GetPosEnd()
}

type ReturnNode struct {
	NodeToReturn Expr
	Pos_Start    *tools.Position
	Pos_end      *tools.Position
}

func (n ReturnNode) expr()         {}
func (n ReturnNode) Print() string { return PrintValueAST(n) }
func (n ReturnNode) Name() string  { return "ReturnNode" }
func (n ReturnNode) GetPosStart() *tools.Position {
	if n.NodeToReturn != nil {
		return n.NodeToReturn.GetPosStart()
	}
	return n.Pos_Start
}
func (n ReturnNode) GetPosEnd() *tools.Position {
	if n.NodeToReturn != nil {
		return n.NodeToReturn.GetPosEnd()
	}
	return n.Pos_end
}

type ContinueNode struct {
	Pos_Start *tools.Position
	Pos_end   *tools.Position
}

func (n ContinueNode) expr()                        {}
func (n ContinueNode) Print() string                { return PrintValueAST(n) }
func (n ContinueNode) Name() string                 { return "ContinueNode" }
func (n ContinueNode) GetPosStart() *tools.Position { return n.Pos_Start }
func (n ContinueNode) GetPosEnd() *tools.Position   { return n.Pos_end }

type BreakNode struct {
	Pos_Start *tools.Position
	Pos_end   *tools.Position
}

func (n BreakNode) expr()                        {}
func (n BreakNode) Print() string                { return PrintValueAST(n) }
func (n BreakNode) Name() string                 { return "BreakNode" }
func (n BreakNode) GetPosStart() *tools.Position { return n.Pos_Start }
func (n BreakNode) GetPosEnd() *tools.Position   { return n.Pos_end }

type DictionaryNode struct {
	VariableDiBuat []Expr
	Pos_Start      *tools.Position
	Pos_end        *tools.Position
}

func (n DictionaryNode) expr()         {}
func (n DictionaryNode) Print() string { return PrintValueAST(n) }
func (n DictionaryNode) Name() string  { return "DictionaryNode" }
func (n DictionaryNode) GetPosStart() *tools.Position {
	if len(n.VariableDiBuat) > 0 {
		return n.VariableDiBuat[0].GetPosStart()
	}
	return n.Pos_Start
}
func (n DictionaryNode) GetPosEnd() *tools.Position {
	if len(n.VariableDiBuat) > 0 {
		return n.VariableDiBuat[len(n.VariableDiBuat)-1].GetPosEnd()
	}
	return n.Pos_end
}

type ArrayTypeNode struct {
	StartNode Expr
	EndNode   Expr
	OfType    Expr
	Pos_Start *tools.Position
	Pos_End   *tools.Position
}

func (n ArrayTypeNode) expr()                        {}
func (n ArrayTypeNode) Print() string                { return PrintValueAST(n) }
func (n ArrayTypeNode) Name() string                 { return "ArrayTypeNode" }
func (n ArrayTypeNode) GetPosStart() *tools.Position { return n.Pos_Start }
func (n ArrayTypeNode) GetPosEnd() *tools.Position   { return n.Pos_End }

type ArrayIndexNode struct {
	Left      Expr
	Index     Expr
	Pos_Start *tools.Position
	Pos_End   *tools.Position
}

func (n ArrayIndexNode) expr()                        {}
func (n ArrayIndexNode) Print() string                { return PrintValueAST(n) }
func (n ArrayIndexNode) Name() string                 { return "ArrayIndexNode" }
func (n ArrayIndexNode) GetPosStart() *tools.Position { return n.Pos_Start }
func (n ArrayIndexNode) GetPosEnd() *tools.Position   { return n.Pos_End }

type ArrayAssignNode struct {
	ArrayAccess ArrayIndexNode
	ValueNode   Expr
	Pos_Start   *tools.Position
	Pos_End     *tools.Position
}

func (n ArrayAssignNode) expr()                        {}
func (n ArrayAssignNode) Print() string                { return PrintValueAST(n) }
func (n ArrayAssignNode) Name() string                 { return "ArrayAssignNode" }
func (n ArrayAssignNode) GetPosStart() *tools.Position { return n.Pos_Start }
func (n ArrayAssignNode) GetPosEnd() *tools.Position   { return n.Pos_End }

type SwitchCase struct {
	Value Expr
	Body  Expr
}

type DependNode struct {
	Value       Expr
	Cases       []SwitchCase
	DefaultCase Expr
	Pos_Start   *tools.Position
	Pos_End     *tools.Position
}

func (n DependNode) expr()                        {}
func (n DependNode) Print() string                { return PrintValueAST(n) }
func (n DependNode) Name() string                 { return "DependNode" }
func (n DependNode) GetPosStart() *tools.Position { return n.Pos_Start }
func (n DependNode) GetPosEnd() *tools.Position   { return n.Pos_End }
