package ui

import (
	"path"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"charm.land/lipgloss/v2"
)

// This file has two small helpers for diffs: a line based syntax highlighter and a word level
// diff. Both work on one line. The highlighter does not know the state of the lines before it,
// so a comment or string that spans several lines is colored only where it starts.

type tokKind byte

const (
	tkPlain tokKind = iota
	tkKeyword
	tkString
	tkComment
	tkNumber
)

// span is a byte range of a line.
type span struct {
	start, end int
	kind       tokKind
}

const (
	maxHighlightLine = 600  // longer lines stay plain
	maxWordTokens    = 200  // more tokens in a line: no word diff
	maxWordCells     = 8000 // tokens(old) * tokens(new) limit for the word diff
)

// language describes the lexical rules of one language family.
type language struct {
	keywords     map[string]bool
	foldCase     bool     // keywords in any case (SQL)
	lineComments []string // for example "//"
	blockOpen    string   // for example "/*"
	blockClose   string
	quotes       string // characters that start a string
	charQuote    bool   // a single quote starts a character literal only when it closes after one character (Rust)
	rawQuotes    string // quotes without backslash escapes (Go backticks, shell single quotes)
}

func words(s string) map[string]bool {
	m := map[string]bool{}
	for _, w := range strings.Fields(s) {
		m[w] = true
	}
	return m
}

var (
	cLike = func(kw string) *language {
		return &language{keywords: words(kw), lineComments: []string{"//"}, blockOpen: "/*", blockClose: "*/", quotes: "\"'"}
	}
	hashLang = func(kw string, quotes string) *language {
		return &language{keywords: words(kw), lineComments: []string{"#"}, quotes: quotes}
	}
)

var languages = map[string]*language{}

func init() {
	golang := cLike("break case chan const continue default defer else fallthrough for func go goto if import interface map package range return select struct switch type var true false nil iota")
	golang.quotes, golang.rawQuotes = "\"'`", "`"
	js := cLike("async await break case catch class const continue debugger default delete do else enum export extends false finally for from function if implements import in instanceof interface let new null of package private protected public return static super switch this throw true try type typeof undefined var void while with yield")
	js.quotes, js.rawQuotes = "\"'`", "`"
	rust := cLike("as async await break const continue crate dyn else enum extern false fn for if impl in let loop match mod move mut pub ref return self Self static struct super trait true type unsafe use where while")
	java := cLike("abstract assert boolean break byte case catch char class const continue default do double else enum extends false final finally float for goto if implements import instanceof int interface long native new null package private protected public return short static strictfp super switch synchronized this throw throws transient true try void volatile while var record sealed yield namespace using string object bool decimal foreach in out ref params readonly override virtual async await is as lock internal partial get set value")
	cc := cLike("auto break case char class const constexpr continue default delete do double else enum explicit extern false float for friend goto if inline int long namespace new nullptr operator private protected public register return short signed sizeof static struct switch template this throw true try typedef typename union unsigned using virtual void volatile while NULL #include #define #ifdef #ifndef #endif #if #else #pragma")
	py := hashLang("and as assert async await break class continue def del elif else except False finally for from global if import in is lambda None nonlocal not or pass raise return True try while with yield self", "\"'")
	sh := hashLang("if then else elif fi for while until do done case esac in function select time return exit break continue local export readonly declare unset set shift echo cd true false", "\"'")
	sh.rawQuotes = "'"
	rb := hashLang("alias and begin break case class def defined do else elsif end ensure false for if in module next nil not or redo rescue retry return self super then true undef unless until when while yield puts require", "\"'")
	yml := hashLang("true false null yes no on off", "\"'")
	toml := hashLang("true false", "\"'")
	php := cLike("abstract and array as break case catch class clone const continue declare default do echo else elseif empty enddeclare endfor endforeach endif endswitch endwhile extends false final finally fn for foreach function global if implements include include_once instanceof interface isset list namespace new null or print private protected public require require_once return static switch throw trait true try unset use var while yield")
	php.lineComments = []string{"//", "#"}
	sql := &language{keywords: words("select from where and or not null insert into values update set delete create table alter drop index view join left right inner outer full cross on as group by order having limit offset union all distinct case when then else end is in like between exists primary key foreign references default unique check constraint begin commit rollback with"),
		foldCase: true, lineComments: []string{"--"}, blockOpen: "/*", blockClose: "*/", quotes: "\"'"}
	json := &language{keywords: words("true false null"), quotes: "\""}

	reg := func(l *language, exts ...string) {
		for _, e := range exts {
			languages[e] = l
		}
	}
	reg(golang, ".go")
	reg(js, ".js", ".jsx", ".mjs", ".cjs", ".ts", ".tsx")
	rust.charQuote = true
	reg(rust, ".rs")
	reg(java, ".java", ".cs", ".kt", ".kts", ".scala", ".swift", ".dart")
	reg(cc, ".c", ".h", ".cc", ".cpp", ".cxx", ".hpp", ".hh", ".m", ".mm")
	reg(py, ".py", ".pyw")
	reg(sh, ".sh", ".bash", ".zsh", ".bashrc")
	reg(rb, ".rb", ".rake", ".gemspec")
	reg(yml, ".yml", ".yaml")
	reg(toml, ".toml", ".ini", ".cfg", ".conf", ".properties")
	reg(php, ".php")
	reg(sql, ".sql")
	reg(json, ".json", ".jsonc")
	languages["Makefile"] = sh
	languages["Dockerfile"] = sh
}

// languageFor returns the rules for a file name, or nil.
func languageFor(file string) *language {
	base := path.Base(file)
	if l, ok := languages[base]; ok {
		return l
	}
	return languages[strings.ToLower(path.Ext(base))]
}

func isIdentStart(c byte) bool {
	return c == '_' || c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z'
}

func isIdentByte(c byte) bool { return isIdentStart(c) || c >= '0' && c <= '9' }

// tokens finds comments, strings, numbers and keywords in one line. Plain text has no span.
func (l *language) tokens(line string) []span {
	if l == nil || len(line) > maxHighlightLine {
		return nil
	}
	var out []span
	if l.blockOpen != "" {
		// Lines inside a block comment often start with a star.
		if t := strings.TrimSpace(line); t == "*" || strings.HasPrefix(t, "* ") || strings.HasPrefix(t, "*/") {
			return []span{{0, len(line), tkComment}}
		}
	}
	for i := 0; i < len(line); {
		c := line[i]
		rest := line[i:]
		switch {
		case l.blockOpen != "" && strings.HasPrefix(rest, l.blockOpen):
			end := len(line)
			if j := strings.Index(rest[len(l.blockOpen):], l.blockClose); j >= 0 {
				end = i + len(l.blockOpen) + j + len(l.blockClose)
			}
			out = append(out, span{i, end, tkComment})
			i = end
		case slices.ContainsFunc(l.lineComments, func(p string) bool { return strings.HasPrefix(rest, p) }) && l.commentStarts(line, i):
			out = append(out, span{i, len(line), tkComment})
			i = len(line)
		case strings.IndexByte(l.quotes, c) >= 0:
			end, ok := l.stringEnd(line, i)
			if ok && c == '\'' && l.charQuote && !l.isCharLiteral(line[i:end]) {
				ok = false
			}
			if !ok && c == '\'' {
				i++ // a lone apostrophe, for example a Rust lifetime
				continue
			}
			out = append(out, span{i, end, tkString})
			i = end
		case c >= '0' && c <= '9' && (i == 0 || !isIdentByte(line[i-1])):
			j := i + 1
			for j < len(line) && (isIdentByte(line[j]) || line[j] == '.' && j+1 < len(line) && line[j+1] >= '0' && line[j+1] <= '9') {
				j++
			}
			out = append(out, span{i, j, tkNumber})
			i = j
		case isIdentStart(c) || c == '#' && l.keywords[readWord(rest)]:
			j := i + 1
			for j < len(line) && isIdentByte(line[j]) {
				j++
			}
			word := line[i:j]
			if l.foldCase {
				word = strings.ToLower(word)
			}
			if l.keywords[word] {
				out = append(out, span{i, j, tkKeyword})
			}
			i = j
		default:
			i++
		}
	}
	return out
}

// readWord returns a preprocessor word such as "#include" at the start of s.
func readWord(s string) string {
	j := 1
	for j < len(s) && isIdentByte(s[j]) {
		j++
	}
	return s[:j]
}

// commentStarts checks that a "#" comment starts at a word edge. "$#" and "${#x}" in shell are not comments.
func (l *language) commentStarts(line string, i int) bool {
	if line[i] != '#' || i == 0 {
		return true
	}
	prev := line[i-1]
	return prev == ' ' || prev == '\t' || prev == ';'
}

// isCharLiteral reports whether lit ('...') holds one character or one escape.
func (l *language) isCharLiteral(lit string) bool {
	body := lit[1 : len(lit)-1]
	if strings.HasPrefix(body, "\\") {
		return true
	}
	return utf8.RuneCountInString(body) == 1
}

// stringEnd returns the end of the string that starts at i. ok is false for a quote without a closing quote.
// A double quote or a backtick without a closing quote runs to the end of the line.
func (l *language) stringEnd(line string, i int) (int, bool) {
	q := line[i]
	raw := strings.IndexByte(l.rawQuotes, q) >= 0
	for j := i + 1; j < len(line); j++ {
		switch {
		case line[j] == '\\' && !raw:
			j++
		case line[j] == q:
			return j + 1, true
		}
	}
	if q == '\'' {
		return len(line), false
	}
	return len(line), true
}

// ---- rendering ----

// styledCode renders one line of code. base is the style of plain text. lang may be nil.
// changed marks byte ranges to emphasize (the changed words of a line).
func (th Theme) styledCode(text string, lang *language, base lipgloss.Style, changed []span) string {
	var toks []span
	if th.Syntax {
		toks = lang.tokens(text)
	}
	if len(toks) == 0 && len(changed) == 0 {
		return base.Render(text)
	}
	kinds := make([]tokKind, len(text))
	for _, s := range toks {
		for i := s.start; i < min(s.end, len(text)); i++ {
			kinds[i] = s.kind
		}
	}
	emph := make([]bool, len(text))
	for _, s := range changed {
		for i := max(s.start, 0); i < min(s.end, len(text)); i++ {
			emph[i] = true
		}
	}
	var b strings.Builder
	for i := 0; i < len(text); {
		j := i + 1
		for j < len(text) && kinds[j] == kinds[i] && emph[j] == emph[i] {
			j++
		}
		st := base
		switch kinds[i] {
		case tkKeyword:
			st = th.SynKeyword
		case tkString:
			st = th.SynString
		case tkComment:
			st = th.SynComment
		case tkNumber:
			st = th.SynNumber
		}
		if emph[i] {
			st = st.Reverse(true)
		}
		b.WriteString(st.Render(text[i:j]))
		i = j
	}
	return b.String()
}

// ---- word diff ----

type wordTok struct {
	text       string
	start, end int
}

func wordClass(r rune) int {
	switch {
	case unicode.IsLetter(r) || unicode.IsDigit(r) || r == '_':
		return 1
	case unicode.IsSpace(r):
		return 2
	}
	return 0 // each other rune is a token of its own
}

func splitWords(s string) []wordTok {
	var out []wordTok
	for i := 0; i < len(s); {
		r, n := utf8.DecodeRuneInString(s[i:])
		cls := wordClass(r)
		j := i + n
		if cls != 0 {
			for j < len(s) {
				r2, n2 := utf8.DecodeRuneInString(s[j:])
				if wordClass(r2) != cls {
					break
				}
				j += n2
			}
		}
		out = append(out, wordTok{s[i:j], i, j})
		i = j
	}
	return out
}

// wordSpans compares two lines word by word. It returns the byte ranges that differ in each line.
// It returns nil for both if the lines share no word (a full replacement is not worth marking)
// or if the lines are too long.
func wordSpans(oldLine, newLine string) (oldSpans, newSpans []span) {
	a, b := splitWords(oldLine), splitWords(newLine)
	if len(a) == 0 || len(b) == 0 || len(a) > maxWordTokens || len(b) > maxWordTokens || len(a)*len(b) > maxWordCells {
		return nil, nil
	}
	// Longest common subsequence of tokens.
	n, m := len(a), len(b)
	lcs := make([][]int32, n+1)
	for i := range lcs {
		lcs[i] = make([]int32, m+1)
	}
	for i := n - 1; i >= 0; i-- {
		for j := m - 1; j >= 0; j-- {
			if a[i].text == b[j].text {
				lcs[i][j] = lcs[i+1][j+1] + 1
			} else {
				lcs[i][j] = max(lcs[i+1][j], lcs[i][j+1])
			}
		}
	}
	keepA, keepB := make([]bool, n), make([]bool, m)
	shared := 0
	for i, j := 0, 0; i < n && j < m; {
		switch {
		case a[i].text == b[j].text:
			keepA[i], keepB[j] = true, true
			if strings.TrimSpace(a[i].text) != "" {
				shared++
			}
			i++
			j++
		case lcs[i+1][j] >= lcs[i][j+1]:
			i++
		default:
			j++
		}
	}
	if shared == 0 {
		return nil, nil
	}
	collect := func(toks []wordTok, keep []bool) []span {
		var out []span
		for i, t := range toks {
			if keep[i] {
				continue
			}
			if k := len(out) - 1; k >= 0 && out[k].end == t.start {
				out[k].end = t.end
			} else {
				out = append(out, span{start: t.start, end: t.end})
			}
		}
		return out
	}
	return collect(a, keepA), collect(b, keepB)
}
