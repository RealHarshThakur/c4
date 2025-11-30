package markdown

type Block interface {
	isBlock()
}

type Inline interface {
	isInline()
}

type Document struct {
	Blocks []Block
}

func NewDocument() *Document {
	return &Document{
		Blocks: make([]Block, 0),
	}
}

func (d *Document) Add(block Block) *Document {
	d.Blocks = append(d.Blocks, block)
	return d
}

type Heading struct {
	Level int
	Text  string
}

func (Heading) isBlock() {}

func H1(text string) Heading { return Heading{Level: 1, Text: text} }
func H2(text string) Heading { return Heading{Level: 2, Text: text} }
func H3(text string) Heading { return Heading{Level: 3, Text: text} }

type Paragraph struct {
	Inlines []Inline
}

func (Paragraph) isBlock() {}

func Para(text string) Paragraph {
	return Paragraph{Inlines: []Inline{Text(text)}}
}

type Text string

func (Text) isInline() {}

type Table struct {
	Headers []string
	Rows    [][]string
}

func (Table) isBlock() {}

func NewTable(headers ...string) *Table {
	return &Table{
		Headers: headers,
		Rows:    make([][]string, 0),
	}
}

func (t *Table) AddRow(cells ...string) *Table {
	t.Rows = append(t.Rows, cells)
	return t
}

type CodeBlock struct {
	Language string
	Code     string
}

func (CodeBlock) isBlock() {}

func Code(language, code string) CodeBlock {
	return CodeBlock{Language: language, Code: code}
}

type HorizontalRule struct{}

func (HorizontalRule) isBlock() {}

func HR() HorizontalRule { return HorizontalRule{} }
