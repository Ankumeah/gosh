package lexer

type Token interface {
	Data() *string
}

type ConstToken struct{}

func (ConstToken) Data() *string { return nil }

type NameToken struct{ data string }

func (t NameToken) Data() *string { return &t.data }

type EqualToken struct{}

func (EqualToken) Data() *string { return nil }

type LitralToken struct {
	typ  Type
	data string
}

func (t LitralToken) Data() *string { return &t.data }
