package analyzer

import (
	"fmt"
	"go/ast"
	"go/token"
	"strings"
	"unicode"

	"golang.org/x/tools/go/analysis"
)

func checkLowerCaseStart(pass *analysis.Pass, pos token.Pos, msg string, lit *ast.BasicLit) {
	if len(msg) == 0 {
		return
	}
	runes := []rune(msg)
	first := runes[0]
	if unicode.IsUpper(first) {
		fixed := string(unicode.ToLower(first)) + string(runes[1:])
		fixedLit := fmt.Sprintf("%q", fixed)
		pass.Report(analysis.Diagnostic{
			Pos:     pos,
			Message: fmt.Sprintf("log message must start with a lowercase letter: %q", msg),
			SuggestedFixes: []analysis.SuggestedFix{
				{
					Message: fmt.Sprintf("Change %q to %q", msg, fixed),
					TextEdits: []analysis.TextEdit{
						{
							Pos:     lit.Pos(),
							End:     lit.End(),
							NewText: []byte(fixedLit),
						},
					},
				},
			},
		})
	}
}

func checkEnglishOnly(pass *analysis.Pass, pos token.Pos, msg string) {
	runes := []rune(msg)

	for _, r := range runes {
		if unicode.IsLetter(r) && (r < 'a' || r > 'z') && (r < 'A' || r > 'Z') {
			pass.Reportf(pos, "log message must be in English only: %q", msg)
			return
		}
	}
}

func checkForbiddenChars(pass *analysis.Pass, pos token.Pos, msg string, lit *ast.BasicLit) {
	runes := []rune(msg)
	prevWasPunct := false

	for _, r := range runes {
		switch {
		case unicode.IsLetter(r):
			prevWasPunct = false

		case r >= '0' && r <= '9':
			prevWasPunct = false

		case r == ' ' || r == '\t':
			prevWasPunct = false

		case isEmoji(r):
			fixed := removeEmojis(msg)
			fixedLit := fmt.Sprintf("%q", fixed)
			pass.Report(analysis.Diagnostic{
				Pos:     pos,
				Message: fmt.Sprintf("log message must not contain emojis: %q", msg),
				SuggestedFixes: []analysis.SuggestedFix{
					{
						Message: fmt.Sprintf("Remove emojis: change %q to %q", msg, fixed),
						TextEdits: []analysis.TextEdit{
							{
								Pos:     lit.Pos(),
								End:     lit.End(),
								NewText: []byte(fixedLit),
							},
						},
					},
				},
			})
			return

		case isPunct(r):
			if prevWasPunct {
				fixed := deduplicatePunct(msg)
				fixedLit := fmt.Sprintf("%q", fixed)
				pass.Report(analysis.Diagnostic{
					Pos:     pos,
					Message: fmt.Sprintf("log message must not contain consecutive punctuation marks: %q", msg),
					SuggestedFixes: []analysis.SuggestedFix{
						{
							Message: fmt.Sprintf("Remove consecutive punctuation: change %q to %q", msg, fixed),
							TextEdits: []analysis.TextEdit{
								{
									Pos:     lit.Pos(),
									End:     lit.End(),
									NewText: []byte(fixedLit),
								},
							},
						},
					},
				})
				return
			}
			prevWasPunct = true

		default:
			pass.Reportf(pos, "log message contains a forbidden character %q: %q", r, msg)
			return
		}
	}
}

func removeEmojis(s string) string {
	var b strings.Builder
	for _, r := range s {
		if !isEmoji(r) {
			b.WriteRune(r)
		}
	}
	return strings.TrimSpace(b.String())
}

func deduplicatePunct(s string) string {
	var b strings.Builder
	prevWasPunct := false
	for _, r := range s {
		if isPunct(r) {
			if !prevWasPunct {
				b.WriteRune(r)
			}
			prevWasPunct = true
		} else {
			b.WriteRune(r)
			prevWasPunct = false
		}
	}
	return b.String()
}

func isPunct(r rune) bool {
	const puncts = `.,;:'"!?-_()[]{}\/|@#$%^&*+=<>~` + "`"
	return strings.ContainsRune(puncts, r)
}

func isEmoji(r rune) bool {
	return (r >= 0x1F300 && r <= 0x1FAFF) ||
		(r >= 0x2600 && r <= 0x27BF) ||
		(r >= 0x2300 && r <= 0x23FF) ||
		(r >= 0xFE00 && r <= 0xFE0F) ||
		(r >= 0x1F000 && r <= 0x1F02F) ||
		(r >= 0x1F0A0 && r <= 0x1F0FF)
}

func checkSensitiveData(pass *analysis.Pass, info *logCallInfo) {
	if lit, ok := info.MsgArg.(*ast.BasicLit); ok {
		raw := unquote(lit.Value)
		if kw, found := containsSensitiveKeyword(raw); found {
			pass.Reportf(lit.Pos(),
				"log message may contain sensitive data (keyword %q found): %q", kw, raw)
		}
	}

	for _, arg := range info.Args {
		checkArgForSensitiveName(pass, arg)
	}
}


func checkArgForSensitiveName(pass *analysis.Pass, arg ast.Expr) {
	switch expr := arg.(type) {
	case *ast.Ident:
		if kw, found := containsSensitiveKeyword(expr.Name); found {
			pass.Reportf(expr.Pos(),
				"log argument may expose sensitive data (variable %q matches keyword %q): consider masking",
				expr.Name, kw)
		}

	case *ast.BinaryExpr:
		checkArgForSensitiveName(pass, expr.X)
		checkArgForSensitiveName(pass, expr.Y)

	case *ast.CallExpr:
		for _, a := range expr.Args {
			checkArgForSensitiveName(pass, a)
		}

	case *ast.SelectorExpr:
		if kw, found := containsSensitiveKeyword(expr.Sel.Name); found {
			pass.Reportf(expr.Sel.Pos(),
				"log argument may expose sensitive data (field %q matches keyword %q): consider masking",
				expr.Sel.Name, kw)
		}
	}
}

func applyRules(pass *analysis.Pass, info *logCallInfo) {
	lit, ok := info.MsgArg.(*ast.BasicLit)
	if !ok {
		if currentConfig.Rules.Sensitive {
			checkSensitiveData(pass, info)
		}
		return
	}

	msg := unquote(lit.Value)
	pos := lit.Pos()

	if currentConfig.Rules.LowercaseStart {
		checkLowerCaseStart(pass, pos, msg, lit)
	}
	if currentConfig.Rules.NoSpecials {
		checkForbiddenChars(pass, pos, msg, lit)
	}
	if currentConfig.Rules.EnglishOnly {
		checkEnglishOnly(pass, pos, msg)
	}
	if currentConfig.Rules.Sensitive {
		checkSensitiveData(pass, info)
	}
}

func unquote(lit string) string {
	if len(lit) < 2 {
		return lit
	}
	return lit[1 : len(lit)-1]
}
