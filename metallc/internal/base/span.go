package base

import (
	"fmt"
	"slices"
	"strings"
)

type Source struct {
	FileName string
	Module   string
	Main     bool
	// Prelude says which of the two prelude files this is, or that it is
	// neither. A file name cannot say it: the name is whatever the author
	// called their file, and a program may be called prelude.met.
	Prelude PreludeKind
	Content []rune
	// Where each line starts in Content, in ascending order.
	lines []int
}

// PreludeKind names the two files the prelude is written in, so the rules
// that hold only inside prelude code can tell them from a program.
type PreludeKind int

const (
	// NotPrelude is every file a program is made of.
	NotPrelude PreludeKind = iota
	// MinPrelude is prelude_min.met, which declares the built-in types and
	// the extern stubs the compiler implements itself.
	MinPrelude
	// StdPrelude is prelude.met, the Metall written on top of them.
	StdPrelude
)

func NewSource(fileName string, module string, main bool, content []rune) *Source {
	return &Source{
		FileName: fileName, Module: module, Main: main, Prelude: NotPrelude, Content: content,
		lines: findLines(content),
	}
}

// NewPreludeSource makes the source of a prelude file, which only the prelude
// build does.
func NewPreludeSource(fileName string, kind PreludeKind, content []rune) *Source {
	return &Source{
		FileName: fileName, Module: "", Main: false, Prelude: kind, Content: content,
		lines: findLines(content),
	}
}

func findLines(content []rune) []int {
	lines := []int{0}
	for i, c := range content {
		if c == '\n' {
			lines = append(lines, i+1)
		}
	}
	return lines
}

// position returns the line and the column of an index into Content. Both
// count from 1.
func (s *Source) position(index int) (row, col int) {
	row, found := slices.BinarySearch(s.lines, index)
	if found {
		row++
	}
	return row, index - s.lines[row-1] + 1
}

type Span struct {
	Source *Source
	Start  int
	End    int
}

func NewSpan(source *Source, start, end int) Span {
	if source == nil {
		panic("source cannot be nil")
	}
	return Span{Source: source, Start: start, End: end}
}

func (s Span) Combine(other Span) Span {
	if s.Source == nil {
		panic(Errorf("cannot combine spans where s.Source is nil"))
	}
	if other.Source == nil {
		panic(Errorf("cannot combine spans where other.Source is nil"))
	}
	if s.Source != other.Source {
		panic(Errorf("cannot combine spans from different sources: %s vs %s", s.Source.FileName, other.Source.FileName))
	}
	start := min(s.Start, other.Start)
	end := max(s.End, other.End)
	return Span{Source: s.Source, Start: start, End: end}
}

func (s Span) String() string {
	if s.Source == nil {
		return "<unknown>"
	}
	row, col := s.StartPos()
	return fmt.Sprintf("%s:%d:%d", s.Source.FileName, row, col)
}

// Print the surrounding lines of the span and underline the span.
func (s Span) StringWithSource(surroundingLines int) string {
	if s.Source == nil || s.Source.Content == nil {
		return s.String()
	}
	srow, scol := s.StartPos()
	erow, ecol := s.EndPos()
	lines := strings.Split(string(s.Source.Content), "\n")
	rowFrom := max(srow-1-surroundingLines, 0)
	rowTo := max(min(erow+surroundingLines, len(lines)), 0)
	var sb strings.Builder
	for i := rowFrom; i < rowTo; i++ {
		sb.WriteString(lines[i])
		sb.WriteString("\n")
		if i == srow-1 {
			for range scol - 1 {
				sb.WriteString(" ")
			}
			if srow == erow {
				for j := scol - 1; j < ecol; j++ {
					sb.WriteString("^")
				}
				if erow < rowTo {
					sb.WriteString("\n")
				}
			} else {
				sb.WriteString("^\n")
			}
		}
		if i == erow-1 && erow != srow {
			for range ecol - 1 {
				sb.WriteString(" ")
			}
			sb.WriteString("^\n")
		}
	}
	return sb.String()
}

func (s Span) BuildDebugLine() string {
	loc := s.String()
	if s.Source == nil || s.Source.Content == nil {
		return loc
	}
	line := strings.SplitN(string(s.Source.Content[s.Start:]), "\n", 2)[0]
	line = strings.TrimSpace(line)
	if len(line) > 20 {
		line = line[:20] + "..."
	}
	return loc + " `" + line + "`"
}

func (s Span) StartPos() (row, col int) {
	return s.Source.position(s.Start)
}

func (s Span) EndPos() (row, col int) {
	return s.Source.position(s.End)
}

// NodeID identifies a parse-tree node.
type NodeID uint64

func (id NodeID) String() string {
	return fmt.Sprintf("n%d", id)
}

// Origin records where a lowered node came from. Node is the authoritative
// identity of the parse-tree node (spans are not identity, desugaring gives
// many nodes the same span); Span is the render-ready location, so consumers
// never need the parse tree to report diagnostics.
type Origin struct {
	Node NodeID
	Span Span
}
