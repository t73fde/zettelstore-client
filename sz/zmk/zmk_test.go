//-----------------------------------------------------------------------------
// Copyright (c) 2020-present Detlef Stern
//
// This file is part of zettelstore-client.
//
// Zettelstore client is licensed under the latest version of the EUPL
// (European Union Public License). Please see file LICENSE.txt for your rights
// and obligations under this license.
//
// SPDX-License-Identifier: EUPL-1.2
// SPDX-FileCopyrightText: 2020-present Detlef Stern
//-----------------------------------------------------------------------------

// Package zmk_test provides some tests for the zettelmarkup parser.
package zmk_test

import (
	"fmt"
	"strings"
	"testing"

	"t73f.de/r/sx"
	"t73f.de/r/zsc/sz/zmk"
	"t73f.de/r/zsx"
	"t73f.de/r/zsx/input"
)

type testCase struct {
	src, exp  string
	allowHTML bool
}
type testCases []testCase
type symbolMap map[string]*sx.Symbol

func replace(s string, sm symbolMap, tcs testCases) testCases {
	var sym string
	if len(sm) > 0 {
		sym = sm[s].GetValue()
	}
	var testcases testCases
	for _, tc := range tcs {
		source := strings.ReplaceAll(tc.src, "$", s)
		want := tc.exp
		if sym != "" {
			want = strings.ReplaceAll(want, "$%", sym)
		}
		want = strings.ReplaceAll(want, "$", s)
		testcases = append(testcases, testCase{source, want, tc.allowHTML})
	}
	return testcases
}

func checkTcs(t *testing.T, tcs testCases) {
	t.Helper()

	var parser zmk.Parser
	for tcn, tc := range tcs {
		t.Run(fmt.Sprintf("TC=%02d,src=%q", tcn, tc.src), func(st *testing.T) {
			st.Helper()
			inp := input.NewInput([]byte(tc.src))
			parser.Initialize(inp, tc.allowHTML)
			ast := parser.Parse()
			found := false
			if got := ast.String(); tc.exp != got {
				st.Errorf("none\nwant=%q\n got=%q", tc.exp, got)
				found = true
			}
			copyAST := zsx.Walk(astWalker{}, ast, nil)
			if got := copyAST.String(); tc.exp != got && !found {
				st.Errorf("copy\nwant=%q\n got=%q", tc.exp, got)
				found = true
			}
			zsx.WalkIt(astWalkerIt{}, ast, nil)
			if got := ast.String(); tc.exp != got && !found {
				st.Errorf("itit\nwant=%q\n got=%q", tc.exp, got)
			}
		})
	}
}

type astWalker struct{}

func (astWalker) VisitBefore(*sx.Pair, *sx.Pair) (sx.Object, bool) { return sx.Nil(), false }
func (astWalker) VisitAfter(node *sx.Pair, _ *sx.Pair) sx.Object   { return node }

type astWalkerIt struct{}

func (astWalkerIt) VisitItBefore(*sx.Pair, *sx.Pair) bool { return false }
func (astWalkerIt) VisitItAfter(*sx.Pair, *sx.Pair)       {}

func TestEdges(t *testing.T) {
	t.Parallel()
	checkTcs(t, testCases{
		{src: "\"\"\"\n; \n0{{0}}{0}\n\"\"\"",
			exp: "(BLOCK (REGION-VERSE () ((DESCRIPTION () (TERM ())) (PARA (TEXT \"0\") (EMBED ((\"0\" . \"\")) (HOSTED \"0\") \"\")))))"},
	})
}

func TestEOL(t *testing.T) {
	t.Parallel()
	checkTcs(t, testCases{
		{src: "", exp: "(BLOCK)"},
		{src: "\n", exp: "(BLOCK)"},
		{src: "\r", exp: "(BLOCK)"},
		{src: "\r\n", exp: "(BLOCK)"},
		{src: "\n\n", exp: "(BLOCK)"},
	})
}

func TestText(t *testing.T) {
	t.Parallel()
	checkTcs(t, testCases{
		{src: "abcd", exp: "(BLOCK (PARA (TEXT \"abcd\")))"},
		{src: "ab cd", exp: "(BLOCK (PARA (TEXT \"ab cd\")))"},
		{src: "abcd ", exp: "(BLOCK (PARA (TEXT \"abcd\")))"},
		{src: " abcd", exp: "(BLOCK (PARA (TEXT \"abcd\")))"},
		{src: "\\", exp: "(BLOCK (PARA (TEXT \"\\\\\")))"},
		{src: "\\\n", exp: "(BLOCK (PARA (TEXT \"\\\\\")))"},
		{src: "\\\ndef", exp: "(BLOCK (PARA (TEXT \"\\\\\") (SOFT) (TEXT \"def\")))"},
		{src: "\\\r", exp: "(BLOCK (PARA (TEXT \"\\\\\")))"},
		{src: "\\\rdef", exp: "(BLOCK (PARA (TEXT \"\\\\\") (SOFT) (TEXT \"def\")))"},
		{src: "\\\r\n", exp: "(BLOCK (PARA (TEXT \"\\\\\")))"},
		{src: "\\\r\ndef", exp: "(BLOCK (PARA (TEXT \"\\\\\") (SOFT) (TEXT \"def\")))"},
		{src: "\\a", exp: "(BLOCK (PARA (TEXT \"a\")))"},
		{src: "\\aa", exp: "(BLOCK (PARA (TEXT \"aa\")))"},
		{src: "a\\a", exp: "(BLOCK (PARA (TEXT \"aa\")))"},
		{src: "\\+", exp: "(BLOCK (PARA (TEXT \"+\")))"},
		{src: "\\ ", exp: "(BLOCK (PARA (TEXT \"\u00a0\")))"},
		{src: "http://a, http://b", exp: "(BLOCK (PARA (TEXT \"http://a, http://b\")))"},
	})
}

func TestSpace(t *testing.T) {
	t.Parallel()
	checkTcs(t, testCases{
		{src: " ", exp: "(BLOCK)"},
		{src: "\t", exp: "(BLOCK)"},
		{src: "  ", exp: "(BLOCK)"},
	})
}

func TestSoftBreak(t *testing.T) {
	t.Parallel()
	checkTcs(t, testCases{
		{src: "x\ny", exp: "(BLOCK (PARA (TEXT \"x\") (SOFT) (TEXT \"y\")))"},
		{src: "z\n", exp: "(BLOCK (PARA (TEXT \"z\")))"},
		{src: " \n ", exp: "(BLOCK)"},
		{src: " \n", exp: "(BLOCK)"},
	})
}

func TestHardBreak(t *testing.T) {
	t.Parallel()
	checkTcs(t, testCases{
		{src: "x%%\ny", exp: "(BLOCK (PARA (TEXT \"x\") (HARD) (TEXT \"y\")))"},
		{src: "%%\ny", exp: "(BLOCK (PARA (HARD) (TEXT \"y\")))"},
		{src: "x%\ny", exp: "(BLOCK (PARA (TEXT \"x%\") (SOFT) (TEXT \"y\")))"},
		{src: "x%% \ny", exp: "(BLOCK (PARA (TEXT \"x\") (HARD) (TEXT \"y\")))"},
		{src: "x%%%\ny", exp: "(BLOCK (PARA (TEXT \"x\") (HARD) (TEXT \"y\")))"},
		{src: "x%%%    \ny", exp: "(BLOCK (PARA (TEXT \"x\") (HARD) (TEXT \"y\")))"},
		{src: "x%\\%\ny", exp: "(BLOCK (PARA (TEXT \"x%%\") (SOFT) (TEXT \"y\")))"},
		{src: "%%\n", exp: "(BLOCK)"},
	})
}

func TestLink(t *testing.T) {
	t.Parallel()
	checkTcs(t, testCases{
		{src: "[", exp: "(BLOCK (PARA (TEXT \"[\")))"},
		{src: "[[", exp: "(BLOCK (PARA (TEXT \"[[\")))"},
		{src: "[[|", exp: "(BLOCK (PARA (TEXT \"[[|\")))"},
		{src: "[[]", exp: "(BLOCK (PARA (TEXT \"[[]\")))"},
		{src: "[[|]", exp: "(BLOCK (PARA (TEXT \"[[|]\")))"},
		{src: "[[]]", exp: "(BLOCK (PARA (TEXT \"[[]]\")))"},
		{src: "[[|]]", exp: "(BLOCK (PARA (TEXT \"[[|]]\")))"},
		{src: "[[ ]]", exp: "(BLOCK (PARA (TEXT \"[[ ]]\")))"},
		{src: "[[\n]]", exp: "(BLOCK (PARA (TEXT \"[[\") (SOFT) (TEXT \"]]\")))"},
		{src: "[[ a]]", exp: "(BLOCK (PARA (LINK () (HOSTED \"a\"))))"},
		{src: "[[a ]]", exp: "(BLOCK (PARA (TEXT \"[[a ]]\")))"},
		{src: "[[a\n]]", exp: "(BLOCK (PARA (TEXT \"[[a\") (SOFT) (TEXT \"]]\")))"},
		{src: "[[a]]", exp: "(BLOCK (PARA (LINK () (HOSTED \"a\"))))"},
		{src: "[[12345678901234]]", exp: "(BLOCK (PARA (LINK () (ZETTEL \"12345678901234\"))))"},
		{src: "[[a]", exp: "(BLOCK (PARA (TEXT \"[[a]\")))"},
		{src: "[[|a]]", exp: "(BLOCK (PARA (TEXT \"[[|a]]\")))"},
		{src: "[[b|]]", exp: "(BLOCK (PARA (TEXT \"[[b|]]\")))"},
		{src: "[[b|a]]", exp: "(BLOCK (PARA (LINK () (HOSTED \"a\") (TEXT \"b\"))))"},
		{src: "[[b| a]]", exp: "(BLOCK (PARA (LINK () (HOSTED \"a\") (TEXT \"b\"))))"},
		{src: "[[b%c|a]]", exp: "(BLOCK (PARA (LINK () (HOSTED \"a\") (TEXT \"b%c\"))))"},
		{src: "[[b%%c|a]]", exp: "(BLOCK (PARA (TEXT \"[[b\") (LITERAL-COMMENT () \"c|a]]\")))"},
		{src: "[[b|a]", exp: "(BLOCK (PARA (TEXT \"[[b|a]\")))"},
		{src: "[[b\nc|a]]", exp: "(BLOCK (PARA (LINK () (HOSTED \"a\") (TEXT \"b\") (SOFT) (TEXT \"c\"))))"},
		{src: "[[b c|a#n]]", exp: "(BLOCK (PARA (LINK () (HOSTED \"a#n\") (TEXT \"b c\"))))"},
		{src: "[[a]]go", exp: "(BLOCK (PARA (LINK () (HOSTED \"a\")) (TEXT \"go\")))"},
		{src: "[[b|a]]{go}", exp: "(BLOCK (PARA (LINK ((\"go\" . \"\")) (HOSTED \"a\") (TEXT \"b\"))))"},
		{src: "[[[[a]]|b]]", exp: "(BLOCK (PARA (TEXT \"[[\") (LINK () (HOSTED \"a\")) (TEXT \"|b]]\")))"},
		{src: "[[a[b]c|d]]", exp: "(BLOCK (PARA (LINK () (HOSTED \"d\") (TEXT \"a[b]c\"))))"},
		{src: "[[[b]c|d]]", exp: "(BLOCK (PARA (TEXT \"[\") (LINK () (HOSTED \"d\") (TEXT \"b]c\"))))"},
		{src: "[[a[]c|d]]", exp: "(BLOCK (PARA (LINK () (HOSTED \"d\") (TEXT \"a[]c\"))))"},
		{src: "[[a[b]|d]]", exp: "(BLOCK (PARA (LINK () (HOSTED \"d\") (TEXT \"a[b]\"))))"},
		{src: "[[\\|]]", exp: "(BLOCK (PARA (LINK () (INVALID \"\\\\|\"))))"},
		{src: "[[\\||a]]", exp: "(BLOCK (PARA (LINK () (HOSTED \"a\") (TEXT \"|\"))))"},
		{src: "[[b\\||a]]", exp: "(BLOCK (PARA (LINK () (HOSTED \"a\") (TEXT \"b|\"))))"},
		{src: "[[b\\|c|a]]", exp: "(BLOCK (PARA (LINK () (HOSTED \"a\") (TEXT \"b|c\"))))"},
		{src: "[[\\]]]", exp: "(BLOCK (PARA (LINK () (INVALID \"\\\\]\"))))"},
		{src: "[[\\]|a]]", exp: "(BLOCK (PARA (LINK () (HOSTED \"a\") (TEXT \"]\"))))"},
		{src: "[[b\\]|a]]", exp: "(BLOCK (PARA (LINK () (HOSTED \"a\") (TEXT \"b]\"))))"},
		{src: "[[\\]\\||a]]", exp: "(BLOCK (PARA (LINK () (HOSTED \"a\") (TEXT \"]|\"))))"},
		{src: "[[http://a]]", exp: "(BLOCK (PARA (LINK () (EXTERNAL \"http://a\"))))"},
		{src: "[[http://a|http://a]]", exp: "(BLOCK (PARA (LINK () (EXTERNAL \"http://a\") (TEXT \"http://a\"))))"},
		{src: "[[[[a]]]]", exp: "(BLOCK (PARA (TEXT \"[[\") (LINK () (HOSTED \"a\")) (TEXT \"]]\")))"},
		{src: "[[query:title]]", exp: "(BLOCK (PARA (LINK () (QUERY \"title\"))))"},
		{src: "[[query:title syntax]]", exp: "(BLOCK (PARA (LINK () (QUERY \"title syntax\"))))"},
		{src: "[[query:title | action]]", exp: "(BLOCK (PARA (LINK () (QUERY \"title | action\"))))"},
		{src: "[[Text|query:title]]", exp: "(BLOCK (PARA (LINK () (QUERY \"title\") (TEXT \"Text\"))))"},
		{src: "[[Text|query:title syntax]]", exp: "(BLOCK (PARA (LINK () (QUERY \"title syntax\") (TEXT \"Text\"))))"},
		{src: "[[Text|query:title | action]]", exp: "(BLOCK (PARA (LINK () (QUERY \"title | action\") (TEXT \"Text\"))))"},
	})
}

func TestEmbed(t *testing.T) {
	t.Parallel()
	checkTcs(t, testCases{
		{src: "{ ", exp: "(BLOCK (PARA (TEXT \"{\")))"},
		{src: "{{", exp: "(BLOCK (PARA (TEXT \"{{\")))"},
		{src: "{{|", exp: "(BLOCK (PARA (TEXT \"{{|\")))"},
		{src: "{{}", exp: "(BLOCK (PARA (TEXT \"{{}\")))"},
		{src: "{{|}", exp: "(BLOCK (PARA (TEXT \"{{|}\")))"},
		{src: "{{}}", exp: "(BLOCK (PARA (TEXT \"{{}}\")))"},
		{src: "{{|}}", exp: "(BLOCK (PARA (TEXT \"{{|}}\")))"},
		{src: "{{ }}", exp: "(BLOCK (PARA (TEXT \"{{ }}\")))"},
		{src: "{{\n}}", exp: "(BLOCK (PARA (TEXT \"{{\") (SOFT) (TEXT \"}}\")))"},
		{src: "{{a }}", exp: "(BLOCK (PARA (TEXT \"{{a }}\")))"},
		{src: "{{a\n}}", exp: "(BLOCK (PARA (TEXT \"{{a\") (SOFT) (TEXT \"}}\")))"},
		{src: "{{a}}", exp: "(BLOCK (PARA (EMBED () (HOSTED \"a\") \"\")))"},
		{src: "{{12345678901234}}", exp: "(BLOCK (PARA (EMBED () (ZETTEL \"12345678901234\") \"\")))"},
		{src: "{{ a}}", exp: "(BLOCK (PARA (EMBED () (HOSTED \"a\") \"\")))"},
		{src: "{{a}", exp: "(BLOCK (PARA (TEXT \"{{a}\")))"},
		{src: "{{|a}}", exp: "(BLOCK (PARA (TEXT \"{{|a}}\")))"},
		{src: "{{b|}}", exp: "(BLOCK (PARA (TEXT \"{{b|}}\")))"},
		{src: "{{b|a}}", exp: "(BLOCK (PARA (EMBED () (HOSTED \"a\") \"\" (TEXT \"b\"))))"},
		{src: "{{b| a}}", exp: "(BLOCK (PARA (EMBED () (HOSTED \"a\") \"\" (TEXT \"b\"))))"},
		{src: "{{b|a}", exp: "(BLOCK (PARA (TEXT \"{{b|a}\")))"},
		{src: "{{b\nc|a}}", exp: "(BLOCK (PARA (EMBED () (HOSTED \"a\") \"\" (TEXT \"b\") (SOFT) (TEXT \"c\"))))"},
		{src: "{{b c|a#n}}", exp: "(BLOCK (PARA (EMBED () (HOSTED \"a#n\") \"\" (TEXT \"b c\"))))"},
		{src: "{{a}}{go}", exp: "(BLOCK (PARA (EMBED ((\"go\" . \"\")) (HOSTED \"a\") \"\")))"},
		{src: "{{{{a}}|b}}", exp: "(BLOCK (PARA (TEXT \"{{\") (EMBED () (HOSTED \"a\") \"\") (TEXT \"|b}}\")))"},
		{src: "{{\\|}}", exp: "(BLOCK (PARA (EMBED () (INVALID \"\\\\|\") \"\")))"},
		{src: "{{\\||a}}", exp: "(BLOCK (PARA (EMBED () (HOSTED \"a\") \"\" (TEXT \"|\"))))"},
		{src: "{{b\\||a}}", exp: "(BLOCK (PARA (EMBED () (HOSTED \"a\") \"\" (TEXT \"b|\"))))"},
		{src: "{{b\\|c|a}}", exp: "(BLOCK (PARA (EMBED () (HOSTED \"a\") \"\" (TEXT \"b|c\"))))"},
		{src: "{{\\}}}", exp: "(BLOCK (PARA (EMBED () (INVALID \"\\\\}\") \"\")))"},
		{src: "{{\\}|a}}", exp: "(BLOCK (PARA (EMBED () (HOSTED \"a\") \"\" (TEXT \"}\"))))"},
		{src: "{{b\\}|a}}", exp: "(BLOCK (PARA (EMBED () (HOSTED \"a\") \"\" (TEXT \"b}\"))))"},
		{src: "{{\\}\\||a}}", exp: "(BLOCK (PARA (EMBED () (HOSTED \"a\") \"\" (TEXT \"}|\"))))"},
		{src: "{{http://a}}", exp: "(BLOCK (PARA (EMBED () (EXTERNAL \"http://a\") \"\")))"},
		{src: "{{http://a|http://a}}", exp: "(BLOCK (PARA (EMBED () (EXTERNAL \"http://a\") \"\" (TEXT \"http://a\"))))"},
		{src: "{{{{a}}}}", exp: "(BLOCK (PARA (TEXT \"{{\") (EMBED () (HOSTED \"a\") \"\") (TEXT \"}}\")))"},
	})
}

func TestCite(t *testing.T) {
	t.Parallel()
	checkTcs(t, testCases{
		{src: "[@", exp: "(BLOCK (PARA (TEXT \"[@\")))"},
		{src: "[@]", exp: "(BLOCK (PARA (TEXT \"[@]\")))"},
		{src: "[@a]", exp: "(BLOCK (PARA (CITE () \"a\")))"},
		{src: "[@ a]", exp: "(BLOCK (PARA (TEXT \"[@ a]\")))"},
		{src: "[@a ]", exp: "(BLOCK (PARA (CITE () \"a\")))"},
		{src: "[@a\n]", exp: "(BLOCK (PARA (CITE () \"a\")))"},
		{src: "[@a\nx]", exp: "(BLOCK (PARA (CITE () \"a\" (SOFT) (TEXT \"x\"))))"},
		{src: "[@a\n\n]", exp: "(BLOCK (PARA (TEXT \"[@a\")) (PARA (TEXT \"]\")))"},
		{src: "[@a,\n]", exp: "(BLOCK (PARA (CITE () \"a\")))"},
		{src: "[@a,n]", exp: "(BLOCK (PARA (CITE () \"a\" (TEXT \"n\"))))"},
		{src: "[@a| n]", exp: "(BLOCK (PARA (CITE () \"a\" (TEXT \"n\"))))"},
		{src: "[@a|n ]", exp: "(BLOCK (PARA (CITE () \"a\" (TEXT \"n\"))))"},
		{src: "[@a,[@b]]", exp: "(BLOCK (PARA (CITE () \"a\" (CITE () \"b\"))))"},
		{src: "[@a]{color=green}", exp: "(BLOCK (PARA (CITE ((\"color\" . \"green\")) \"a\")))"},
	})
	checkTcs(t, testCases{
		{src: "[@a\n\n]", exp: "(BLOCK (PARA (TEXT \"[@a\")) (PARA (TEXT \"]\")))"},
	})
}

func TestEndnote(t *testing.T) {
	t.Parallel()
	checkTcs(t, testCases{
		{src: "[^", exp: "(BLOCK (PARA (TEXT \"[^\")))"},
		{src: "[^]", exp: "(BLOCK)"},
		{src: "[^abc]", exp: "(BLOCK (PARA (ENDNOTE () (TEXT \"abc\"))))"},
		{src: "[^abc ]", exp: "(BLOCK (PARA (ENDNOTE () (TEXT \"abc\"))))"},
		{src: "[^abc\ndef]", exp: "(BLOCK (PARA (ENDNOTE () (TEXT \"abc\") (SOFT) (TEXT \"def\"))))"},
		{src: "[^abc\n\ndef]", exp: "(BLOCK (PARA (TEXT \"[^abc\")) (PARA (TEXT \"def]\")))"},
		{src: "[^abc[^def]]", exp: "(BLOCK (PARA (ENDNOTE () (TEXT \"abc\") (ENDNOTE () (TEXT \"def\")))))"},
		{src: "[^abc]{-}", exp: "(BLOCK (PARA (ENDNOTE ((\"-\" . \"\")) (TEXT \"abc\"))))"},
	})
	checkTcs(t, testCases{
		{src: "[^abc\n\ndef]", exp: "(BLOCK (PARA (TEXT \"[^abc\")) (PARA (TEXT \"def]\")))"},
	})
}

func TestMark(t *testing.T) {
	t.Parallel()
	checkTcs(t, testCases{
		{src: "[!", exp: "(BLOCK (PARA (TEXT \"[!\")))"},
		{src: "[!\n", exp: "(BLOCK (PARA (TEXT \"[!\")))"},
		{src: "[!]", exp: "(BLOCK (PARA (MARK () \"\")))"},
		{src: "[!][!]", exp: "(BLOCK (PARA (MARK () \"\") (MARK () \"\")))"},
		{src: "[! ]", exp: "(BLOCK (PARA (TEXT \"[! ]\")))"},
		{src: "[!a]", exp: "(BLOCK (PARA (MARK () \"a\")))"},
		{src: "[!a][!a]", exp: "(BLOCK (PARA (MARK () \"a\") (MARK () \"a\")))"},
		{src: "[!a ]", exp: "(BLOCK (PARA (TEXT \"[!a ]\")))"},
		{src: "[!a_]", exp: "(BLOCK (PARA (MARK () \"a_\")))"},
		{src: "[!a_][!a]", exp: "(BLOCK (PARA (MARK () \"a_\") (MARK () \"a\")))"},
		{src: "[!a-b]", exp: "(BLOCK (PARA (MARK () \"a-b\")))"},
		{src: "[!a|b]", exp: "(BLOCK (PARA (MARK () \"a\" (TEXT \"b\"))))"},
		{src: "[!a|]", exp: "(BLOCK (PARA (MARK () \"a\")))"},
		{src: "[!|b]", exp: "(BLOCK (PARA (MARK () \"\" (TEXT \"b\"))))"},
		{src: "[!|b ]", exp: "(BLOCK (PARA (MARK () \"\" (TEXT \"b\"))))"},
		{src: "[!|b c]", exp: "(BLOCK (PARA (MARK () \"\" (TEXT \"b c\"))))"},
		{src: "[!a|b]{-}", exp: "(BLOCK (PARA (MARK ((\"-\" . \"\")) \"a\" (TEXT \"b\"))))"},
	})
}

func TestComment(t *testing.T) {
	t.Parallel()
	checkTcs(t, testCases{
		{src: "%", exp: "(BLOCK (PARA (TEXT \"%\")))"},
		{src: "%%", exp: "(BLOCK (PARA (LITERAL-COMMENT () \"\")))"},
		{src: "%\n", exp: "(BLOCK (PARA (TEXT \"%\")))"},
		{src: "%%\n", exp: "(BLOCK)"},
		{src: "%%\r", exp: "(BLOCK)"},
		{src: "%%\r\n", exp: "(BLOCK)"},
		{src: "%%a", exp: "(BLOCK (PARA (LITERAL-COMMENT () \"a\")))"},
		{src: "%%%a", exp: "(BLOCK (PARA (LITERAL-COMMENT () \"a\")))"},
		{src: "%% a", exp: "(BLOCK (PARA (LITERAL-COMMENT () \"a\")))"},
		{src: "%%%  a", exp: "(BLOCK (PARA (LITERAL-COMMENT () \"a\")))"},
		{src: "%% % a", exp: "(BLOCK (PARA (LITERAL-COMMENT () \"% a\")))"},
		{src: "%%a", exp: "(BLOCK (PARA (LITERAL-COMMENT () \"a\")))"},
		{src: "a%%b", exp: "(BLOCK (PARA (TEXT \"a\") (LITERAL-COMMENT () \"b\")))"},
		{src: "a %%b", exp: "(BLOCK (PARA (TEXT \"a \") (LITERAL-COMMENT () \"b\")))"},
		{src: " %%b", exp: "(BLOCK (PARA (LITERAL-COMMENT () \"b\")))"},
		{src: "%%b ", exp: "(BLOCK (PARA (LITERAL-COMMENT () \"b \")))"},
		{src: "100%", exp: "(BLOCK (PARA (TEXT \"100%\")))"},
		{src: "%%{=}a", exp: "(BLOCK (PARA (LITERAL-COMMENT ((\"\" . \"\")) \"a\")))"},
	})
}

func TestFormat(t *testing.T) {
	symMap := symbolMap{
		"_": zsx.SymFormatEmph,
		"*": zsx.SymFormatStrong,
		">": zsx.SymFormatInsert,
		"~": zsx.SymFormatDelete,
		"^": zsx.SymFormatSuper,
		",": zsx.SymFormatSub,
		"#": zsx.SymFormatMark,
		":": zsx.SymFormatSpan,
	}
	t.Parallel()
	// Not for Insert / '>', because collision with quoted list
	// Not for Quote / '"', because escaped representation.
	for _, ch := range []string{"_", "*", "~", "^", ",", "#", ":"} {
		checkTcs(t, replace(ch, symMap, testCases{
			{src: "$", exp: "(BLOCK (PARA (TEXT \"$\")))"},
			{src: "$$", exp: "(BLOCK (PARA (TEXT \"$$\")))"},
			{src: "$$$", exp: "(BLOCK (PARA (TEXT \"$$$\")))"},
			{src: "$$$$", exp: "(BLOCK (PARA ($% ())))"},
		}))
	}
	// Not for Quote / '"', because escaped representation.
	for _, ch := range []string{"_", "*", ">", "~", "^", ",", "#", ":"} {
		checkTcs(t, replace(ch, symMap, testCases{
			{src: "$$a$$", exp: "(BLOCK (PARA ($% () (TEXT \"a\"))))"},
			{src: "$$a$$$", exp: "(BLOCK (PARA ($% () (TEXT \"a\")) (TEXT \"$\")))"},
			{src: "$$$a$$", exp: "(BLOCK (PARA ($% () (TEXT \"$a\"))))"},
			{src: "$$$a$$$", exp: "(BLOCK (PARA ($% () (TEXT \"$a\")) (TEXT \"$\")))"},
			{src: "$\\$", exp: "(BLOCK (PARA (TEXT \"$$\")))"},
			{src: "$\\$$", exp: "(BLOCK (PARA (TEXT \"$$$\")))"},
			{src: "$$\\$", exp: "(BLOCK (PARA (TEXT \"$$$\")))"},
			{src: "$$a\\$$", exp: "(BLOCK (PARA (TEXT \"$$a$$\")))"},
			{src: "$$a$\\$", exp: "(BLOCK (PARA (TEXT \"$$a$$\")))"},
			{src: "$$a\\$$$", exp: "(BLOCK (PARA ($% () (TEXT \"a$\"))))"},
			{src: "$$a\na$$", exp: "(BLOCK (PARA ($% () (TEXT \"a\") (SOFT) (TEXT \"a\"))))"},
			{src: "$$a\n\na$$", exp: "(BLOCK (PARA (TEXT \"$$a\")) (PARA (TEXT \"a$$\")))"},
			{src: "$$a$${go}", exp: "(BLOCK (PARA ($% ((\"go\" . \"\")) (TEXT \"a\"))))"},
		}))
		checkTcs(t, replace(ch, symMap, testCases{
			{src: "$$a\n\na$$", exp: "(BLOCK (PARA (TEXT \"$$a\")) (PARA (TEXT \"a$$\")))"},
		}))
	}
	checkTcs(t, replace(`"`, symbolMap{`"`: zsx.SymFormatQuote}, testCases{
		{src: "$", exp: "(BLOCK (PARA (TEXT \"\\\"\")))"},
		{src: "$$", exp: "(BLOCK (PARA (TEXT \"\\\"\\\"\")))"},
		{src: "$$$", exp: "(BLOCK (PARA (TEXT \"\\\"\\\"\\\"\")))"},
		{src: "$$$$", exp: "(BLOCK (PARA ($% ())))"},

		{src: "$$a$$", exp: "(BLOCK (PARA ($% () (TEXT \"a\"))))"},
		{src: "$$a$$$", exp: "(BLOCK (PARA ($% () (TEXT \"a\")) (TEXT \"\\\"\")))"},
		{src: "$$$a$$", exp: "(BLOCK (PARA ($% () (TEXT \"\\\"a\"))))"},
		{src: "$$$a$$$", exp: "(BLOCK (PARA ($% () (TEXT \"\\\"a\")) (TEXT \"\\\"\")))"},
		{src: "$\\$", exp: "(BLOCK (PARA (TEXT \"\\\"\\\"\")))"},
		{src: "$\\$$", exp: "(BLOCK (PARA (TEXT \"\\\"\\\"\\\"\")))"},
		{src: "$$\\$", exp: "(BLOCK (PARA (TEXT \"\\\"\\\"\\\"\")))"},
		{src: "$$a\\$$", exp: "(BLOCK (PARA (TEXT \"\\\"\\\"a\\\"\\\"\")))"},
		{src: "$$a$\\$", exp: "(BLOCK (PARA (TEXT \"\\\"\\\"a\\\"\\\"\")))"},
		{src: "$$a\\$$$", exp: "(BLOCK (PARA ($% () (TEXT \"a\\\"\"))))"},
		{src: "$$a\na$$", exp: "(BLOCK (PARA ($% () (TEXT \"a\") (SOFT) (TEXT \"a\"))))"},
		{src: "$$a\n\na$$", exp: "(BLOCK (PARA (TEXT \"\\\"\\\"a\")) (PARA (TEXT \"a\\\"\\\"\")))"},
		{src: "$$a$${go}", exp: "(BLOCK (PARA ($% ((\"go\" . \"\")) (TEXT \"a\"))))"},
	}))
	checkTcs(t, testCases{
		{src: "__****__", exp: "(BLOCK (PARA (FORMAT-EMPH () (FORMAT-STRONG ()))))"},
		{src: "__**a**__", exp: "(BLOCK (PARA (FORMAT-EMPH () (FORMAT-STRONG () (TEXT \"a\")))))"},
		{src: "__**__**", exp: "(BLOCK (PARA (TEXT \"__\") (FORMAT-STRONG () (TEXT \"__\"))))"},
	})
}

func TestLiteral(t *testing.T) {
	symMap := symbolMap{
		"`": zsx.SymLiteralCode,
		"'": zsx.SymLiteralInput,
		"=": zsx.SymLiteralOutput,
	}
	t.Parallel()
	for _, ch := range []string{"`", "'", "="} {
		checkTcs(t, replace(ch, symMap, testCases{
			{src: "$", exp: "(BLOCK (PARA (TEXT \"$\")))"},
			{src: "$$", exp: "(BLOCK (PARA (TEXT \"$$\")))"},
			{src: "$$$", exp: "(BLOCK (PARA (TEXT \"$$$\")))"},
			{src: "$$$$", exp: "(BLOCK (PARA ($% () \"\")))"},
			{src: "$$a$$", exp: "(BLOCK (PARA ($% () \"a\")))"},
			{src: "$$a$$$", exp: "(BLOCK (PARA ($% () \"a\") (TEXT \"$\")))"},
			{src: "$$$a$$", exp: "(BLOCK (PARA ($% () \"$a\")))"},
			{src: "$$$a$$$", exp: "(BLOCK (PARA ($% () \"$a\") (TEXT \"$\")))"},
			{src: "$\\$", exp: "(BLOCK (PARA (TEXT \"$$\")))"},
			{src: "$\\$$", exp: "(BLOCK (PARA (TEXT \"$$$\")))"},
			{src: "$$\\$", exp: "(BLOCK (PARA (TEXT \"$$$\")))"},
			{src: "$$a\\$$", exp: "(BLOCK (PARA (TEXT \"$$a$$\")))"},
			{src: "$$a$\\$", exp: "(BLOCK (PARA (TEXT \"$$a$$\")))"},
			{src: "$$a\\$$$", exp: "(BLOCK (PARA ($% () \"a$\")))"},
			{src: "$$a$${go}", exp: "(BLOCK (PARA ($% ((\"go\" . \"\")) \"a\")))"},
		}))
	}
	checkTcs(t, testCases{
		{src: "``<script `` abc", exp: "(BLOCK (PARA (LITERAL-CODE () \"<script \") (TEXT \" abc\")))"},
		{src: "''````''", exp: "(BLOCK (PARA (LITERAL-INPUT () \"````\")))"},
		{src: "''``a``''", exp: "(BLOCK (PARA (LITERAL-INPUT () \"``a``\")))"},
		{src: "''``''``", exp: "(BLOCK (PARA (LITERAL-INPUT () \"``\") (TEXT \"``\")))"},
		{src: "''\\'''", exp: "(BLOCK (PARA (LITERAL-INPUT () \"'\")))"},
	})
}

func TestLiteralMath(t *testing.T) {
	t.Parallel()
	checkTcs(t, testCases{
		{src: "$", exp: "(BLOCK (PARA (TEXT \"$\")))"},
		{src: "$$", exp: "(BLOCK (PARA (TEXT \"$$\")))"},
		{src: "$$$", exp: "(BLOCK (PARA (TEXT \"$$$\")))"},
		{src: "$$$$", exp: "(BLOCK (PARA (LITERAL-MATH () \"\")))"},
		{src: "$$a$$", exp: "(BLOCK (PARA (LITERAL-MATH () \"a\")))"},
		{src: "$$a$$$", exp: "(BLOCK (PARA (LITERAL-MATH () \"a\") (TEXT \"$\")))"},
		{src: "$$$a$$", exp: "(BLOCK (PARA (LITERAL-MATH () \"$a\")))"},
		{src: "$$$a$$$", exp: "(BLOCK (PARA (LITERAL-MATH () \"$a\") (TEXT \"$\")))"},
		{src: `$\$`, exp: "(BLOCK (PARA (TEXT \"$$\")))"},
		{src: `$\$$`, exp: "(BLOCK (PARA (TEXT \"$$$\")))"},
		{src: `$$\$`, exp: "(BLOCK (PARA (TEXT \"$$$\")))"},
		{src: `$$a\$$`, exp: "(BLOCK (PARA (LITERAL-MATH () \"a\\\\\")))"},
		{src: `$$a$\$`, exp: "(BLOCK (PARA (TEXT \"$$a$$\")))"},
		{src: `$$a\$$$`, exp: "(BLOCK (PARA (LITERAL-MATH () \"a\\\\\") (TEXT \"$\")))"},
		{src: "$$a$${go}", exp: "(BLOCK (PARA (LITERAL-MATH ((\"go\" . \"\")) \"a\")))"},
	})
}

func TestMixFormatCode(t *testing.T) {
	t.Parallel()
	checkTcs(t, testCases{
		{src: "__abc__\n**def**", exp: "(BLOCK (PARA (FORMAT-EMPH () (TEXT \"abc\")) (SOFT) (FORMAT-STRONG () (TEXT \"def\"))))"},
		{src: "''abc''\n==def==", exp: "(BLOCK (PARA (LITERAL-INPUT () \"abc\") (SOFT) (LITERAL-OUTPUT () \"def\")))"},
		{src: "__abc__\n==def==", exp: "(BLOCK (PARA (FORMAT-EMPH () (TEXT \"abc\")) (SOFT) (LITERAL-OUTPUT () \"def\")))"},
		{src: "__abc__\n``def``", exp: "(BLOCK (PARA (FORMAT-EMPH () (TEXT \"abc\")) (SOFT) (LITERAL-CODE () \"def\")))"},
		{src: "\"\"ghi\"\"\n::abc::\n``def``\n",
			exp: "(BLOCK (PARA (FORMAT-QUOTE () (TEXT \"ghi\")) (SOFT) (FORMAT-SPAN () (TEXT \"abc\")) (SOFT) (LITERAL-CODE () \"def\")))",
		},
	})
}

func TestNDash(t *testing.T) {
	t.Parallel()
	checkTcs(t, testCases{
		{src: "--", exp: "(BLOCK (PARA (TEXT \"\u2013\")))"},
		{src: "a--b", exp: "(BLOCK (PARA (TEXT \"a\u2013b\")))"},
	})
}

func TestEntity(t *testing.T) {
	t.Parallel()
	checkTcs(t, testCases{
		{src: "&", exp: "(BLOCK (PARA (TEXT \"&\")))"},
		{src: "&;", exp: "(BLOCK (PARA (TEXT \"&;\")))"},
		{src: "&#;", exp: "(BLOCK (PARA (TEXT \"&#;\")))"},
		{src: "&#1a;", exp: "(BLOCK (PARA (TEXT \"&#1a;\")))"},
		{src: "&#x;", exp: "(BLOCK (PARA (TEXT \"&#x;\")))"},
		{src: "&#x0z;", exp: "(BLOCK (PARA (TEXT \"&#x0z;\")))"},
		{src: "&1;", exp: "(BLOCK (PARA (TEXT \"&1;\")))"},
		{src: "&#9;", exp: "(BLOCK (PARA (TEXT \"&#9;\")))"}, // Numeric entities below space are not allowed.
		{src: "&#x1f;", exp: "(BLOCK (PARA (TEXT \"&#x1f;\")))"},

		// Good cases
		{src: "&lt;", exp: "(BLOCK (PARA (TEXT \"<\")))"},
		{src: "&#48;", exp: "(BLOCK (PARA (TEXT \"0\")))"},
		{src: "&#x4A;", exp: "(BLOCK (PARA (TEXT \"J\")))"},
		{src: "&#X4a;", exp: "(BLOCK (PARA (TEXT \"J\")))"},
		{src: "&hellip;", exp: "(BLOCK (PARA (TEXT \"\u2026\")))"},
		{src: "&nbsp;", exp: "(BLOCK (PARA (TEXT \"\u00a0\")))"},
		{src: "E: &amp;,&#63;;&#x63;.", exp: "(BLOCK (PARA (TEXT \"E: &,?;c.\")))"},
	})
}

func TestVerbatimZettel(t *testing.T) {
	t.Parallel()
	checkTcs(t, testCases{
		{src: "@@@\n@@@", exp: "(BLOCK)"},
		{src: "@@@\nabc\n@@@", exp: "(BLOCK (VERBATIM-ZETTEL () \"abc\"))"},
		{src: "@@@@def\nabc\n@@@@",
			exp: "(BLOCK (VERBATIM-ZETTEL ((\"\" . \"def\")) \"abc\"))"},
		{src: "@@@html\n<h1>abc</h1>\n@@@@", allowHTML: true,
			exp: "(BLOCK (VERBATIM-HTML ((\"\" . \"html\")) \"<h1>abc</h1>\"))"},
		{src: "@@@html\n<h1>abc</h1>\n@@@@", allowHTML: false,
			exp: "(BLOCK (VERBATIM-CODE ((\"\" . \"html\")) \"<h1>abc</h1>\"))"},
	})
}

func TestVerbatimCode(t *testing.T) {
	t.Parallel()
	checkTcs(t, testCases{
		{src: "```\n```", exp: "(BLOCK)"},
		{src: "```\nabc\n```", exp: "(BLOCK (VERBATIM-CODE () \"abc\"))"},
		{src: "```\nabc\n````", exp: "(BLOCK (VERBATIM-CODE () \"abc\"))"},
		{src: "````\nabc\n````", exp: "(BLOCK (VERBATIM-CODE () \"abc\"))"},
		{src: "````\nabc\n```\n````", exp: "(BLOCK (VERBATIM-CODE () \"abc\\n```\"))"},
		{src: "````go\nabc\n````", exp: "(BLOCK (VERBATIM-CODE ((\"\" . \"go\")) \"abc\"))"},
	})
}

func TestVerbatimEval(t *testing.T) {
	t.Parallel()
	checkTcs(t, testCases{
		{src: "~~~\n~~~", exp: "(BLOCK)"},
		{src: "~~~\nabc\n~~~", exp: "(BLOCK (VERBATIM-EVAL () \"abc\"))"},
		{src: "~~~\nabc\n~~~~", exp: "(BLOCK (VERBATIM-EVAL () \"abc\"))"},
		{src: "~~~~\nabc\n~~~~", exp: "(BLOCK (VERBATIM-EVAL () \"abc\"))"},
		{src: "~~~~\nabc\n~~~\n~~~~", exp: "(BLOCK (VERBATIM-EVAL () \"abc\\n~~~\"))"},
		{src: "~~~~go\nabc\n~~~~", exp: "(BLOCK (VERBATIM-EVAL ((\"\" . \"go\")) \"abc\"))"},
	})
}

func TestVerbatimMath(t *testing.T) {
	t.Parallel()
	checkTcs(t, testCases{
		{src: "$$$\n$$$", exp: "(BLOCK)"},
		{src: "$$$\nabc\n$$$", exp: "(BLOCK (VERBATIM-MATH () \"abc\"))"},
		{src: "$$$\nabc\n$$$$", exp: "(BLOCK (VERBATIM-MATH () \"abc\"))"},
		{src: "$$$$\nabc\n$$$$", exp: "(BLOCK (VERBATIM-MATH () \"abc\"))"},
		{src: "$$$$\nabc\n$$$\n$$$$", exp: "(BLOCK (VERBATIM-MATH () \"abc\\n$$$\"))"},
		{src: "$$$$go\nabc\n$$$$", exp: "(BLOCK (VERBATIM-MATH ((\"\" . \"go\")) \"abc\"))"},
	})
}

func TestVerbatimComment(t *testing.T) {
	t.Parallel()
	checkTcs(t, testCases{
		{src: "%%%\n%%%", exp: "(BLOCK)"},
		{src: "%%%\nabc\n%%%", exp: "(BLOCK (VERBATIM-COMMENT () \"abc\"))"},
		{src: "%%%%go\nabc\n%%%%", exp: "(BLOCK (VERBATIM-COMMENT ((\"\" . \"go\")) \"abc\"))"},
	})
}

func TestPara(t *testing.T) {
	t.Parallel()
	checkTcs(t, testCases{
		{src: "a\n\nb", exp: "(BLOCK (PARA (TEXT \"a\")) (PARA (TEXT \"b\")))"},
		{src: "a\n \nb", exp: "(BLOCK (PARA (TEXT \"a\")) (PARA (TEXT \"b\")))"},
	})
}

func TestSpanRegion(t *testing.T) {
	t.Parallel()
	checkTcs(t, testCases{
		{src: ":::\n:::", exp: "(BLOCK)"},
		{src: ":::\nabc\n:::", exp: "(BLOCK (REGION-BLOCK () ((PARA (TEXT \"abc\")))))"},
		{src: ":::\nabc\n::::", exp: "(BLOCK (REGION-BLOCK () ((PARA (TEXT \"abc\")))))"},
		{src: "::::\nabc\n::::", exp: "(BLOCK (REGION-BLOCK () ((PARA (TEXT \"abc\")))))"},
		{src: "::::\nabc\n:::\ndef\n:::\n::::", exp: "(BLOCK (REGION-BLOCK () ((PARA (TEXT \"abc\")) (REGION-BLOCK () ((PARA (TEXT \"def\")))))))"},
		{src: ":::{go}\n:::a", exp: "(BLOCK (REGION-BLOCK ((\"go\" . \"\")) () (TEXT \"a\")))"},
		{src: ":::\nabc\n::: def ", exp: "(BLOCK (REGION-BLOCK () ((PARA (TEXT \"abc\"))) (TEXT \"def\")))"},
	})
}

func TestQuoteRegion(t *testing.T) {
	t.Parallel()
	checkTcs(t, testCases{
		{src: "<<<\n<<<", exp: "(BLOCK)"},
		{src: "<<<\nabc\n<<<", exp: "(BLOCK (REGION-QUOTE () ((PARA (TEXT \"abc\")))))"},
		{src: "<<<\nabc\n<<<<", exp: "(BLOCK (REGION-QUOTE () ((PARA (TEXT \"abc\")))))"},
		{src: "<<<<\nabc\n<<<<", exp: "(BLOCK (REGION-QUOTE () ((PARA (TEXT \"abc\")))))"},
		{src: "<<<<\nabc\n<<<\ndef\n<<<\n<<<<", exp: "(BLOCK (REGION-QUOTE () ((PARA (TEXT \"abc\")) (REGION-QUOTE () ((PARA (TEXT \"def\")))))))"},
		{src: "<<<go\n<<< a", exp: "(BLOCK (REGION-QUOTE ((\"\" . \"go\")) () (TEXT \"a\")))"},
		{src: "<<<\nabc\n<<< def ", exp: "(BLOCK (REGION-QUOTE () ((PARA (TEXT \"abc\"))) (TEXT \"def\")))"},
	})
}

func TestVerseRegion(t *testing.T) {
	t.Parallel()
	checkTcs(t, replace("\"", nil, testCases{
		{src: "$$$\n$$$", exp: "(BLOCK)"},
		{src: "$$$\nabc\n$$$", exp: "(BLOCK (REGION-VERSE () ((PARA (TEXT \"abc\")))))"},
		{src: "$$$\nabc\n$$$$", exp: "(BLOCK (REGION-VERSE () ((PARA (TEXT \"abc\")))))"},
		{src: "$$$$\nabc\n$$$$", exp: "(BLOCK (REGION-VERSE () ((PARA (TEXT \"abc\")))))"},
		{src: "$$$\nabc\ndef\n$$$", exp: "(BLOCK (REGION-VERSE () ((PARA (TEXT \"abc\") (HARD) (TEXT \"def\")))))"},
		{src: "$$$$\nabc\n$$$\ndef\n$$$\n$$$$", exp: "(BLOCK (REGION-VERSE () ((PARA (TEXT \"abc\")) (REGION-VERSE () ((PARA (TEXT \"def\")))))))"},
		{src: "$$$go\n$$$x", exp: "(BLOCK (REGION-VERSE ((\"\" . \"go\")) () (TEXT \"x\")))"},
		{src: "$$$\nabc\n$$$ def ", exp: "(BLOCK (REGION-VERSE () ((PARA (TEXT \"abc\"))) (TEXT \"def\")))"},
		{src: "$$$\n space \n$$$", exp: "(BLOCK (REGION-VERSE () ((PARA (TEXT \"\u00a0space\u00a0\")))))"},
		{src: "$$$\n  spaces  \n$$$", exp: "(BLOCK (REGION-VERSE () ((PARA (TEXT \"\u00a0\u00a0spaces\u00a0\u00a0\")))))"},
		{src: "$$$\n  spaces  \n space  \n$$$", exp: "(BLOCK (REGION-VERSE () ((PARA (TEXT \"\u00a0\u00a0spaces\u00a0\u00a0\") (HARD) (TEXT \"\u00a0space\u00a0\u00a0\")))))"},
		{src: "$$$\n space space \n$$$", exp: "(BLOCK (REGION-VERSE () ((PARA (TEXT \"\u00a0space\u00a0space\u00a0\")))))"},
	}))
}

func TestHeading(t *testing.T) {
	t.Parallel()
	checkTcs(t, testCases{
		{src: "=h", exp: "(BLOCK (PARA (TEXT \"=h\")))"},
		{src: "= h", exp: "(BLOCK (PARA (TEXT \"= h\")))"},
		{src: "==h", exp: "(BLOCK (PARA (TEXT \"==h\")))"},
		{src: "== h", exp: "(BLOCK (PARA (TEXT \"== h\")))"},
		{src: "===h", exp: "(BLOCK (PARA (TEXT \"===h\")))"},
		{src: "===", exp: "(BLOCK (PARA (TEXT \"===\")))"},
		{src: "=== h", exp: "(BLOCK (HEADING () 1 (TEXT \"h\")))"},
		{src: "===  h", exp: "(BLOCK (HEADING () 1 (TEXT \"h\")))"},
		{src: "==== h", exp: "(BLOCK (HEADING () 2 (TEXT \"h\")))"},
		{src: "===== h", exp: "(BLOCK (HEADING () 3 (TEXT \"h\")))"},
		{src: "====== h", exp: "(BLOCK (HEADING () 4 (TEXT \"h\")))"},
		{src: "======= h", exp: "(BLOCK (HEADING () 5 (TEXT \"h\")))"},
		{src: "======== h", exp: "(BLOCK (HEADING () 5 (TEXT \"h\")))"},
		{src: "=", exp: "(BLOCK (PARA (TEXT \"=\")))"},
		{src: "=== h=__=a__", exp: "(BLOCK (HEADING () 1 (TEXT \"h=\") (FORMAT-EMPH () (TEXT \"=a\"))))"},
		{src: "=\n", exp: "(BLOCK (PARA (TEXT \"=\")))"},
		{src: "a=", exp: "(BLOCK (PARA (TEXT \"a=\")))"},
		{src: " =", exp: "(BLOCK (PARA (TEXT \"=\")))"},
		{src: "=== h\na", exp: "(BLOCK (HEADING () 1 (TEXT \"h\")) (PARA (TEXT \"a\")))"},
		{src: "=== h i {-}", exp: "(BLOCK (HEADING ((\"-\" . \"\")) 1 (TEXT \"h i\")))"},
		{src: "=== h {{a}}", exp: "(BLOCK (HEADING () 1 (TEXT \"h \") (EMBED () (HOSTED \"a\") \"\")))"},
		{src: "=== h{{a}}", exp: "(BLOCK (HEADING () 1 (TEXT \"h\") (EMBED () (HOSTED \"a\") \"\")))"},
		{src: "=== {{a}}", exp: "(BLOCK (HEADING () 1 (EMBED () (HOSTED \"a\") \"\")))"},
		{src: "=== h {{a}}{-}", exp: "(BLOCK (HEADING () 1 (TEXT \"h \") (EMBED ((\"-\" . \"\")) (HOSTED \"a\") \"\")))"},
		{src: "=== h {{a}} {-}", exp: "(BLOCK (HEADING ((\"-\" . \"\")) 1 (TEXT \"h \") (EMBED () (HOSTED \"a\") \"\")))"},
		{src: "=== h {-}{{a}}", exp: "(BLOCK (HEADING ((\"-\" . \"\")) 1 (TEXT \"h\")))"},
		{src: "=== h{id=abc}", exp: "(BLOCK (HEADING ((\"id\" . \"abc\")) 1 (TEXT \"h\")))"},
		{src: "=== h\n=== h", exp: "(BLOCK (HEADING () 1 (TEXT \"h\")) (HEADING () 1 (TEXT \"h\")))"},
	})
}

func TestHRule(t *testing.T) {
	t.Parallel()
	checkTcs(t, testCases{
		{src: "-", exp: "(BLOCK (PARA (TEXT \"-\")))"},
		{src: "---", exp: "(BLOCK (THEMATIC ()))"},
		{src: "----", exp: "(BLOCK (THEMATIC ()))"},
		{src: "---A", exp: "(BLOCK (THEMATIC ((\"\" . \"A\"))))"},
		{src: "---A-", exp: "(BLOCK (THEMATIC ((\"\" . \"A-\"))))"},
		{src: "-1", exp: "(BLOCK (PARA (TEXT \"-1\")))"},
		{src: "2-1", exp: "(BLOCK (PARA (TEXT \"2-1\")))"},
		{src: "---  {  go  }  ", exp: "(BLOCK (THEMATIC ((\"go\" . \"\"))))"},
		{src: "---  {  .go  }  ", exp: "(BLOCK (THEMATIC ((\"class\" . \"go\"))))"},
		{src: `---{lang=zmk}`, exp: "(BLOCK (THEMATIC ((\"lang\" . \"zmk\"))))"},
		{src: `---{lang="zmk"}`, exp: "(BLOCK (THEMATIC ((\"lang\" . \"zmk\"))))"},
	})
}

func TestList(t *testing.T) {
	t.Parallel()
	// No ">" in the following, because quotation lists may have empty items.
	for _, ch := range []string{"*", "#"} {
		checkTcs(t, replace(ch, nil, testCases{
			{src: "$", exp: "(BLOCK (PARA (TEXT \"$\")))"},
			{src: "$$", exp: "(BLOCK (PARA (TEXT \"$$\")))"},
			{src: "$$$", exp: "(BLOCK (PARA (TEXT \"$$$\")))"},
			{src: "$ ", exp: "(BLOCK (PARA (TEXT \"$\")))"},
			{src: "$$ ", exp: "(BLOCK (PARA (TEXT \"$$\")))"},
			{src: "$$$ ", exp: "(BLOCK (PARA (TEXT \"$$$\")))"},
		}))
	}
	checkTcs(t, testCases{
		{src: "* abc", exp: "(BLOCK (UNORDERED () (ITEM () (PARA (TEXT \"abc\")))))"},
		{src: "** abc", exp: "(BLOCK (UNORDERED () (ITEM () (UNORDERED () (ITEM () (PARA (TEXT \"abc\")))))))"},
		{src: "*** abc", exp: "(BLOCK (UNORDERED () (ITEM () (UNORDERED () (ITEM () (UNORDERED () (ITEM () (PARA (TEXT \"abc\")))))))))"},
		{src: "**** abc", exp: "(BLOCK (UNORDERED () (ITEM () (UNORDERED () (ITEM () (UNORDERED () (ITEM () (UNORDERED () (ITEM () (PARA (TEXT \"abc\")))))))))))"},
		{src: "** abc\n**** def", exp: "(BLOCK (UNORDERED () (ITEM () (UNORDERED () (ITEM () (PARA (TEXT \"abc\")) (UNORDERED () (ITEM () (UNORDERED () (ITEM () (PARA (TEXT \"def\")))))))))))"},
		{src: "* abc\ndef", exp: "(BLOCK (UNORDERED () (ITEM () (PARA (TEXT \"abc\")))) (PARA (TEXT \"def\")))"},
		{src: "* abc\n def", exp: "(BLOCK (UNORDERED () (ITEM () (PARA (TEXT \"abc\")))) (PARA (TEXT \"def\")))"},
		{src: "* abc\n* def", exp: "(BLOCK (UNORDERED () (ITEM () (PARA (TEXT \"abc\"))) (ITEM () (PARA (TEXT \"def\")))))"},
		{src: "* abc\n  def", exp: "(BLOCK (UNORDERED () (ITEM () (PARA (TEXT \"abc\") (SOFT) (TEXT \"def\")))))"},
		{src: "* abc\n   def", exp: "(BLOCK (UNORDERED () (ITEM () (PARA (TEXT \"abc\") (SOFT) (TEXT \"def\")))))"},
		{src: "* abc\n\ndef", exp: "(BLOCK (UNORDERED () (ITEM () (PARA (TEXT \"abc\")))) (PARA (TEXT \"def\")))"},
		{src: "* abc\n\n def", exp: "(BLOCK (UNORDERED () (ITEM () (PARA (TEXT \"abc\")))) (PARA (TEXT \"def\")))"},
		{src: "* abc\n\n  def", exp: "(BLOCK (UNORDERED () (ITEM () (PARA (TEXT \"abc\")) (PARA (TEXT \"def\")))))"},
		{src: "* abc\n\n   def", exp: "(BLOCK (UNORDERED () (ITEM () (PARA (TEXT \"abc\")) (PARA (TEXT \"def\")))))"},
		{src: "* abc\n** def", exp: "(BLOCK (UNORDERED () (ITEM () (PARA (TEXT \"abc\")) (UNORDERED () (ITEM () (PARA (TEXT \"def\")))))))"},
		{src: "* abc\n** def\n* ghi", exp: "(BLOCK (UNORDERED () (ITEM () (PARA (TEXT \"abc\")) (UNORDERED () (ITEM () (PARA (TEXT \"def\"))))) (ITEM () (PARA (TEXT \"ghi\")))))"},
		{src: "* abc\n\n  def\n* ghi", exp: "(BLOCK (UNORDERED () (ITEM () (PARA (TEXT \"abc\")) (PARA (TEXT \"def\"))) (ITEM () (PARA (TEXT \"ghi\")))))"},
		{src: "* abc\n** def\n   ghi\n  jkl", exp: "(BLOCK (UNORDERED () (ITEM () (PARA (TEXT \"abc\")) (UNORDERED () (ITEM () (PARA (TEXT \"def\") (SOFT) (TEXT \"ghi\")))) (PARA (TEXT \"jkl\")))))"},

		// A list does not last beyond a region
		{src: ":::\n# abc\n:::\n# def", exp: "(BLOCK (REGION-BLOCK () ((ORDERED () (ITEM () (PARA (TEXT \"abc\")))))) (ORDERED () (ITEM () (PARA (TEXT \"def\")))))"},

		// A HRule creates a new list
		{src: "* abc\n---\n* def", exp: "(BLOCK (UNORDERED () (ITEM () (PARA (TEXT \"abc\")))) (THEMATIC ()) (UNORDERED () (ITEM () (PARA (TEXT \"def\")))))"},

		// Changing list type adds a new list
		{src: "* abc\n# def", exp: "(BLOCK (UNORDERED () (ITEM () (PARA (TEXT \"abc\")))) (ORDERED () (ITEM () (PARA (TEXT \"def\")))))"},

		// Quotation lists may have empty items
		{src: ">", exp: "(BLOCK (QUOTATION ()))"},

		// Empty continuation
		{src: "* abc\n  ", exp: "(BLOCK (UNORDERED () (ITEM () (PARA (TEXT \"abc\")))))"},

		// a thematic break and a hard break separate two lists
		{src: "* abc\n* def\n---\n* ghi", exp: "(BLOCK (UNORDERED () (ITEM () (PARA (TEXT \"abc\"))) (ITEM () (PARA (TEXT \"def\")))) (THEMATIC ()) (UNORDERED () (ITEM () (PARA (TEXT \"ghi\")))))"},
		{src: "* abc\n* def\n%%\n* ghi", exp: "(BLOCK (UNORDERED () (ITEM () (PARA (TEXT \"abc\"))) (ITEM () (PARA (TEXT \"def\")))) (UNORDERED () (ITEM () (PARA (TEXT \"ghi\")))))"},
	})
}

func TestQuoteList(t *testing.T) {
	t.Parallel()
	checkTcs(t, testCases{
		{src: "> w1 w2", exp: "(BLOCK (QUOTATION () (ITEM () (PARA (TEXT \"w1 w2\")))))"},
		{src: "> w1\n> w2", exp: "(BLOCK (QUOTATION () (ITEM () (PARA (TEXT \"w1\") (SOFT) (TEXT \"w2\")))))"},
		{src: "> w1\n>w2", exp: "(BLOCK (QUOTATION () (ITEM () (PARA (TEXT \"w1\")))) (PARA (TEXT \">w2\")))"},
		{src: "> w1\n>\n>w2", exp: "(BLOCK (QUOTATION () (ITEM () (PARA (TEXT \"w1\")))) (PARA (TEXT \">w2\")))"},
		{src: "> w1\n> \n> w2", exp: "(BLOCK (QUOTATION () (ITEM () (PARA (TEXT \"w1\") (SOFT) (TEXT \"w2\")))))"},
		// {src: "> w1\n> \n> w2", exp: "(BLOCK (QUOTATION () (ITEM () (PARA (TEXT \"w1\")))) (BLOCK (PARA (TEXT \"w2\")))))"},
		// {src: "> w1\n>---\n> w2", exp: "(BLOCK (QUOTATION () (ITEM () (PARA (TEXT \"w1\") (SOFT) (TEXT \"w2\")))))"},
	})
}

func TestEnumAfterPara(t *testing.T) {
	t.Parallel()
	checkTcs(t, testCases{
		{src: "abc\n* def", exp: "(BLOCK (PARA (TEXT \"abc\")) (UNORDERED () (ITEM () (PARA (TEXT \"def\")))))"},
		{src: "abc\n*def", exp: "(BLOCK (PARA (TEXT \"abc\") (SOFT) (TEXT \"*def\")))"},
	})
}

func TestDescription(t *testing.T) {
	t.Parallel()
	checkTcs(t, testCases{
		{src: ";", exp: "(BLOCK (PARA (TEXT \";\")))"},
		{src: "; ", exp: "(BLOCK (PARA (TEXT \";\")))"},
		{src: "; abc", exp: "(BLOCK (DESCRIPTION () (TERM () (TEXT \"abc\"))))"},
		{src: "; abc\ndef", exp: "(BLOCK (DESCRIPTION () (TERM () (TEXT \"abc\"))) (PARA (TEXT \"def\")))"},
		{src: "; abc\n def", exp: "(BLOCK (DESCRIPTION () (TERM () (TEXT \"abc\"))) (PARA (TEXT \"def\")))"},
		{src: "; abc\n  def", exp: "(BLOCK (DESCRIPTION () (TERM () (TEXT \"abc\") (SOFT) (TEXT \"def\"))))"},
		{src: "; abc\n  def\n  ghi", exp: "(BLOCK (DESCRIPTION () (TERM () (TEXT \"abc\") (SOFT) (TEXT \"def\") (SOFT) (TEXT \"ghi\"))))"},
		{src: ":", exp: "(BLOCK (PARA (TEXT \":\")))"},
		{src: ": ", exp: "(BLOCK (PARA (TEXT \":\")))"},
		{src: ": abc", exp: "(BLOCK (PARA (TEXT \": abc\")))"},
		{src: "; abc\n: def",
			exp: "(BLOCK (DESCRIPTION () (TERM () (TEXT \"abc\")) (DETAIL (ENTRY () (PARA (TEXT \"def\"))))))"},
		{src: "; abc\n: def\nghi",
			exp: "(BLOCK (DESCRIPTION () (TERM () (TEXT \"abc\")) (DETAIL (ENTRY () (PARA (TEXT \"def\"))))) (PARA (TEXT \"ghi\")))"},
		{src: "; abc\n: def\n ghi",
			exp: "(BLOCK (DESCRIPTION () (TERM () (TEXT \"abc\")) (DETAIL (ENTRY () (PARA (TEXT \"def\"))))) (PARA (TEXT \"ghi\")))"},
		{src: "; abc\n: def\n  ghi",
			exp: "(BLOCK (DESCRIPTION () (TERM () (TEXT \"abc\")) (DETAIL (ENTRY () (PARA (TEXT \"def\") (SOFT) (TEXT \"ghi\"))))))"},
		{src: "; abc\n: def\n\n  ghi",
			exp: "(BLOCK (DESCRIPTION () (TERM () (TEXT \"abc\")) (DETAIL (ENTRY () (PARA (TEXT \"def\")) (PARA (TEXT \"ghi\"))))))"},
		{src: "; abc\n: def\n\n  ghi\n\n  jkl",
			exp: "(BLOCK (DESCRIPTION () (TERM () (TEXT \"abc\")) (DETAIL (ENTRY () (PARA (TEXT \"def\")) (PARA (TEXT \"ghi\")) (PARA (TEXT \"jkl\"))))))"},
		{src: "; abc\n:", exp: "(BLOCK (DESCRIPTION () (TERM () (TEXT \"abc\"))) (PARA (TEXT \":\")))"},
		{src: "; abc\n: def\n: ghi",
			exp: "(BLOCK (DESCRIPTION () (TERM () (TEXT \"abc\")) (DETAIL (ENTRY () (PARA (TEXT \"def\"))) (ENTRY () (PARA (TEXT \"ghi\"))))))"},
		{src: "; abc\n: def\n; ghi\n: jkl",
			exp: "(BLOCK (DESCRIPTION () (TERM () (TEXT \"abc\")) (DETAIL (ENTRY () (PARA (TEXT \"def\")))) (TERM () (TEXT \"ghi\")) (DETAIL (ENTRY () (PARA (TEXT \"jkl\"))))))"},

		// Empty description
		{src: "; abc\n: ", exp: "(BLOCK (DESCRIPTION () (TERM () (TEXT \"abc\"))) (PARA (TEXT \":\")))"},
		{src: "; abc\n; def\n: ghi",
			exp: "(BLOCK (DESCRIPTION () (TERM () (TEXT \"abc\")) (DETAIL) (TERM () (TEXT \"def\")) (DETAIL (ENTRY () (PARA (TEXT \"ghi\"))))))"},
		// Empty continuation of detail
		{src: "; abc\n: def\n  ", exp: "(BLOCK (DESCRIPTION () (TERM () (TEXT \"abc\")) (DETAIL (ENTRY () (PARA (TEXT \"def\"))))))"},

		{src: "; T1\n: D1\n\n  D2\n: T2\n  T3",
			exp: `(BLOCK (DESCRIPTION () (TERM () (TEXT "T1")) (DETAIL (ENTRY () (PARA (TEXT "D1")) (PARA (TEXT "D2"))) (ENTRY () (PARA (TEXT "T2") (SOFT) (TEXT "T3"))))))`},
		{src: "; T1\n: D1\n\n  D2\n\n  D3\n: T2\n  T3",
			exp: `(BLOCK (DESCRIPTION () (TERM () (TEXT "T1")) (DETAIL (ENTRY () (PARA (TEXT "D1")) (PARA (TEXT "D2")) (PARA (TEXT "D3"))) (ENTRY () (PARA (TEXT "T2") (SOFT) (TEXT "T3"))))))`},
		{src: "; Word\n: Definition\n\n  Para\n  Line",
			exp: `(BLOCK (DESCRIPTION () (TERM () (TEXT "Word")) (DETAIL (ENTRY () (PARA (TEXT "Definition")) (PARA (TEXT "Para") (SOFT) (TEXT "Line"))))))`},
	})
}

func TestTable(t *testing.T) {
	t.Parallel()
	checkTcs(t, testCases{
		{src: "|", exp: "(BLOCK)"},
		{src: "||", exp: "(BLOCK (TABLE () () (ROW () (CELL ()))))"},
		{src: "| |", exp: "(BLOCK (TABLE () () (ROW () (CELL ()))))"},
		{src: "|||", exp: "(BLOCK (TABLE () () (ROW () (CELL ()) (CELL ()))))"},
		{src: "|a", exp: "(BLOCK (TABLE () () (ROW () (CELL () (TEXT \"a\")))))"},
		{src: "| a", exp: "(BLOCK (TABLE () () (ROW () (CELL () (TEXT \"a\")))))"},
		{src: "|a|", exp: "(BLOCK (TABLE () () (ROW () (CELL () (TEXT \"a\")))))"},
		{src: "|a| ", exp: "(BLOCK (TABLE () () (ROW () (CELL () (TEXT \"a\")) (CELL ()))))"},
		{src: "|a|b", exp: "(BLOCK (TABLE () () (ROW () (CELL () (TEXT \"a\")) (CELL () (TEXT \"b\")))))"},
		{src: "|a|b|", exp: "(BLOCK (TABLE () () (ROW () (CELL () (TEXT \"a\")) (CELL () (TEXT \"b\")))))"},
		{src: "|a\n|b", exp: "(BLOCK (TABLE () () (ROW () (CELL () (TEXT \"a\"))) (ROW () (CELL () (TEXT \"b\")))))"},
		{src: "|a|b\n|c|d", exp: "(BLOCK (TABLE () () (ROW () (CELL () (TEXT \"a\")) (CELL () (TEXT \"b\"))) (ROW () (CELL () (TEXT \"c\")) (CELL () (TEXT \"d\")))))"},
		{src: "|a\n|\n|b", exp: "(BLOCK (TABLE () () (ROW () (CELL () (TEXT \"a\"))) (ROW () (CELL ())) (ROW () (CELL () (TEXT \"b\")))))"},
		{src: "|a\n|\n|", exp: "(BLOCK (TABLE () () (ROW () (CELL () (TEXT \"a\"))) (ROW () (CELL ())) (ROW () (CELL ()))))"},
		{src: "|%", exp: "(BLOCK)"},
		{src: "|=a", exp: "(BLOCK (TABLE () (ROW () (CELL () (TEXT \"a\")))))"},
		{src: "|= a", exp: "(BLOCK (TABLE () (ROW () (CELL () (TEXT \"a\")))))"},
		{src: "|=< a", exp: "(BLOCK (TABLE () (ROW () (CELL ((align . \"left\")) (TEXT \"a\")))))"},
		{src: "|= <a", exp: "(BLOCK (TABLE () (ROW () (CELL () (TEXT \"<a\")))))"},
		{src: "|=a\n|b", exp: "(BLOCK (TABLE () (ROW () (CELL () (TEXT \"a\"))) (ROW () (CELL () (TEXT \"b\")))))"},
		{src: "|=a|\n|b|", exp: "(BLOCK (TABLE () (ROW () (CELL () (TEXT \"a\"))) (ROW () (CELL () (TEXT \"b\")))))"},
		{src: "|a|b\n|%---\n|c|d", exp: "(BLOCK (TABLE () () (ROW () (CELL () (TEXT \"a\")) (CELL () (TEXT \"b\"))) (ROW () (CELL () (TEXT \"c\")) (CELL () (TEXT \"d\")))))"},
		{src: "|a|b\n|c", exp: "(BLOCK (TABLE () () (ROW () (CELL () (TEXT \"a\")) (CELL () (TEXT \"b\"))) (ROW () (CELL () (TEXT \"c\")) (CELL ()))))"},
		{src: "|=<a>\n|b|c", exp: "(BLOCK (TABLE () (ROW () (CELL ((align . \"left\")) (TEXT \"a\")) (CELL ())) (ROW () (CELL ((align . \"right\")) (TEXT \"b\")) (CELL () (TEXT \"c\")))))"},
		{src: "|=<a|=b>\n||", exp: "(BLOCK (TABLE () (ROW () (CELL ((align . \"left\")) (TEXT \"a\")) (CELL ((align . \"right\")) (TEXT \"b\"))) (ROW () (CELL ()) (CELL ((align . \"right\"))))))"},
		{src: "|=a\n|:b", exp: "(BLOCK (TABLE () (ROW () (CELL () (TEXT \"a\"))) (ROW () (CELL ((align . \"center\")) (TEXT \"b\")))))"},
		{src: "|=a\n|: b", exp: "(BLOCK (TABLE () (ROW () (CELL () (TEXT \"a\"))) (ROW () (CELL ((align . \"center\")) (TEXT \"b\")))))"},
		{src: "|=a\n|:b|:c", exp: "(BLOCK (TABLE () (ROW () (CELL () (TEXT \"a\")) (CELL ())) (ROW () (CELL ((align . \"center\")) (TEXT \"b\")) (CELL ((align . \"center\")) (TEXT \"c\")))))"},
		{src: "|=a\n|: b|: c", exp: "(BLOCK (TABLE () (ROW () (CELL () (TEXT \"a\")) (CELL ())) (ROW () (CELL ((align . \"center\")) (TEXT \"b\")) (CELL ((align . \"center\")) (TEXT \"c\")))))"},
		{src: "|=a <\n|:b", exp: "(BLOCK (TABLE () (ROW () (CELL ((align . \"left\")) (TEXT \"a\"))) (ROW () (CELL ((align . \"center\")) (TEXT \"b\")))))"},
		{src: "|=a <\n|: b", exp: "(BLOCK (TABLE () (ROW () (CELL ((align . \"left\")) (TEXT \"a\"))) (ROW () (CELL ((align . \"center\")) (TEXT \"b\")))))"},
	})
}

func TestTransclude(t *testing.T) {
	t.Parallel()
	checkTcs(t, testCases{
		{src: "{{{a}}}", exp: "(BLOCK (TRANSCLUDE () (HOSTED \"a\")))"},
		{src: "{{{a}}}b", exp: "(BLOCK (TRANSCLUDE ((\"\" . \"b\")) (HOSTED \"a\")))"},
		{src: "{{{a}}}}", exp: "(BLOCK (TRANSCLUDE () (HOSTED \"a\")))"},
		{src: "{{{a\\}}}}", exp: "(BLOCK (TRANSCLUDE () (INVALID \"a\\\\}\")))"},
		{src: "{{{a\\}}}}b", exp: "(BLOCK (TRANSCLUDE ((\"\" . \"b\")) (INVALID \"a\\\\}\")))"},
		{src: "{{{a}}", exp: "(BLOCK (PARA (TEXT \"{\") (EMBED () (HOSTED \"a\") \"\")))"},
		{src: "{{{a}}}{go=b}", exp: "(BLOCK (TRANSCLUDE ((\"go\" . \"b\")) (HOSTED \"a\")))"},
	})
}

func TestBlockAttr(t *testing.T) {
	t.Parallel()
	checkTcs(t, testCases{
		{src: ":::go\na\n:::", exp: "(BLOCK (REGION-BLOCK ((\"\" . \"go\")) ((PARA (TEXT \"a\")))))"},
		{src: ":::go=\na\n:::", exp: "(BLOCK (REGION-BLOCK ((\"\" . \"go\")) ((PARA (TEXT \"a\")))))"},
		{src: ":::{}\na\n:::", exp: "(BLOCK (REGION-BLOCK () ((PARA (TEXT \"a\")))))"},
		{src: ":::{ }\na\n:::", exp: "(BLOCK (REGION-BLOCK () ((PARA (TEXT \"a\")))))"},
		{src: ":::{.go}\na\n:::", exp: "(BLOCK (REGION-BLOCK ((\"class\" . \"go\")) ((PARA (TEXT \"a\")))))"},
		{src: ":::{=go}\na\n:::", exp: "(BLOCK (REGION-BLOCK ((\"\" . \"go\")) ((PARA (TEXT \"a\")))))"},
		{src: ":::{go}\na\n:::", exp: "(BLOCK (REGION-BLOCK ((\"go\" . \"\")) ((PARA (TEXT \"a\")))))"},
		{src: ":::{go=py}\na\n:::", exp: "(BLOCK (REGION-BLOCK ((\"go\" . \"py\")) ((PARA (TEXT \"a\")))))"},
		{src: ":::{.go=py}\na\n:::", exp: "(BLOCK (REGION-BLOCK () ((PARA (TEXT \"a\")))))"},
		{src: ":::{go=}\na\n:::", exp: "(BLOCK (REGION-BLOCK ((\"go\" . \"\")) ((PARA (TEXT \"a\")))))"},
		{src: ":::{.go=}\na\n:::", exp: "(BLOCK (REGION-BLOCK () ((PARA (TEXT \"a\")))))"},
		{src: ":::{go py}\na\n:::", exp: "(BLOCK (REGION-BLOCK ((\"go\" . \"\") (\"py\" . \"\")) ((PARA (TEXT \"a\")))))"},
		{src: ":::{go\npy}\na\n:::", exp: "(BLOCK (REGION-BLOCK ((\"go\" . \"\") (\"py\" . \"\")) ((PARA (TEXT \"a\")))))"},
		{src: ":::{.go py}\na\n:::", exp: "(BLOCK (REGION-BLOCK ((\"class\" . \"go\") (\"py\" . \"\")) ((PARA (TEXT \"a\")))))"},
		{src: ":::{go .py}\na\n:::", exp: "(BLOCK (REGION-BLOCK ((\"class\" . \"py\") (\"go\" . \"\")) ((PARA (TEXT \"a\")))))"},
		{src: ":::{.go py=3}\na\n:::", exp: "(BLOCK (REGION-BLOCK ((\"class\" . \"go\") (\"py\" . \"3\")) ((PARA (TEXT \"a\")))))"},
		{src: ":::  {  go  }  \na\n:::", exp: "(BLOCK (REGION-BLOCK ((\"go\" . \"\")) ((PARA (TEXT \"a\")))))"},
		{src: ":::  {  .go  }  \na\n:::", exp: "(BLOCK (REGION-BLOCK ((\"class\" . \"go\")) ((PARA (TEXT \"a\")))))"},
	})
	checkTcs(t, replace("\"", nil, testCases{
		{src: ":::{py=3}\na\n:::", exp: "(BLOCK (REGION-BLOCK ((\"py\" . \"3\")) ((PARA (TEXT \"a\")))))"},
		{src: ":::{py=$2 3$}\na\n:::", exp: "(BLOCK (REGION-BLOCK ((\"py\" . \"2 3\")) ((PARA (TEXT \"a\")))))"},
		{src: ":::{py=$2\\$3$}\na\n:::", exp: "(BLOCK (REGION-BLOCK ((\"py\" . \"2\\\"3\")) ((PARA (TEXT \"a\")))))"},
		{src: ":::{py=2$3}\na\n:::", exp: "(BLOCK (REGION-BLOCK ((\"py\" . \"2\\\"3\")) ((PARA (TEXT \"a\")))))"},
		{src: ":::{py=$2\n3$}\na\n:::", exp: "(BLOCK (REGION-BLOCK ((\"py\" . \"2\\n3\")) ((PARA (TEXT \"a\")))))"},
		{src: ":::{py=$2 3}\na\n:::", exp: "(BLOCK (REGION-BLOCK () ((PARA (TEXT \"a\")))))"},
		{src: ":::{py=2 py=3}\na\n:::", exp: "(BLOCK (REGION-BLOCK ((\"py\" . \"2 3\")) ((PARA (TEXT \"a\")))))"},
		{src: ":::{.go .py}\na\n:::", exp: "(BLOCK (REGION-BLOCK ((\"class\" . \"go py\")) ((PARA (TEXT \"a\")))))"},
		{src: ":::{go go}\na\n:::", exp: "(BLOCK (REGION-BLOCK ((\"go\" . \"\")) ((PARA (TEXT \"a\")))))"},
		{src: ":::{=py =go}\na\n:::", exp: "(BLOCK (REGION-BLOCK ((\"\" . \"go\")) ((PARA (TEXT \"a\")))))"},
	}))
}

func TestInlineAttr(t *testing.T) {
	t.Parallel()
	checkTcs(t, testCases{
		{src: "::a::{}", exp: "(BLOCK (PARA (FORMAT-SPAN () (TEXT \"a\"))))"},
		{src: "::a::{ }", exp: "(BLOCK (PARA (FORMAT-SPAN () (TEXT \"a\"))))"},
		{src: "::a::{.go}", exp: "(BLOCK (PARA (FORMAT-SPAN ((\"class\" . \"go\")) (TEXT \"a\"))))"},
		{src: "::a::{=go}", exp: "(BLOCK (PARA (FORMAT-SPAN ((\"\" . \"go\")) (TEXT \"a\"))))"},
		{src: "::a::{go}", exp: "(BLOCK (PARA (FORMAT-SPAN ((\"go\" . \"\")) (TEXT \"a\"))))"},
		{src: "::a::{go=py}", exp: "(BLOCK (PARA (FORMAT-SPAN ((\"go\" . \"py\")) (TEXT \"a\"))))"},
		{src: "::a::{.go=py}", exp: "(BLOCK (PARA (FORMAT-SPAN () (TEXT \"a\")) (TEXT \"{.go=py}\")))"},
		{src: "::a::{go=}", exp: "(BLOCK (PARA (FORMAT-SPAN ((\"go\" . \"\")) (TEXT \"a\"))))"},
		{src: "::a::{.go=}", exp: "(BLOCK (PARA (FORMAT-SPAN () (TEXT \"a\")) (TEXT \"{.go=}\")))"},
		{src: "::a::{go py}", exp: "(BLOCK (PARA (FORMAT-SPAN ((\"go\" . \"\") (\"py\" . \"\")) (TEXT \"a\"))))"},
		{src: "::a::{go\npy}", exp: "(BLOCK (PARA (FORMAT-SPAN ((\"go\" . \"\") (\"py\" . \"\")) (TEXT \"a\"))))"},
		{src: "::a::{.go py}", exp: "(BLOCK (PARA (FORMAT-SPAN ((\"class\" . \"go\") (\"py\" . \"\")) (TEXT \"a\"))))"},
		{src: "::a::{go .py}", exp: "(BLOCK (PARA (FORMAT-SPAN ((\"class\" . \"py\") (\"go\" . \"\")) (TEXT \"a\"))))"},
		{src: "::a::{  \n go \n .py\n  \n}", exp: "(BLOCK (PARA (FORMAT-SPAN ((\"class\" . \"py\") (\"go\" . \"\")) (TEXT \"a\"))))"},
		{src: "::a::{  \n go \n .py\n\n}", exp: "(BLOCK (PARA (FORMAT-SPAN ((\"class\" . \"py\") (\"go\" . \"\")) (TEXT \"a\"))))"},
		{src: "::a::{\ngo\n}", exp: "(BLOCK (PARA (FORMAT-SPAN ((\"go\" . \"\")) (TEXT \"a\"))))"},
	})
	checkTcs(t, testCases{
		{src: "::a::{py=3}", exp: "(BLOCK (PARA (FORMAT-SPAN ((\"py\" . \"3\")) (TEXT \"a\"))))"},
		{src: "::a::{py=\"2 3\"}", exp: "(BLOCK (PARA (FORMAT-SPAN ((\"py\" . \"2 3\")) (TEXT \"a\"))))"},
		{src: "::a::{py=\"2\\\"3\"}", exp: "(BLOCK (PARA (FORMAT-SPAN ((\"py\" . \"2\\\"3\")) (TEXT \"a\"))))"},
		{src: "::a::{py=2\"3}", exp: "(BLOCK (PARA (FORMAT-SPAN ((\"py\" . \"2\\\"3\")) (TEXT \"a\"))))"},
		{src: "::a::{py=\"2\n3\"}", exp: "(BLOCK (PARA (FORMAT-SPAN ((\"py\" . \"2\\n3\")) (TEXT \"a\"))))"},
		{src: "::a::{py=\"2 3}", exp: "(BLOCK (PARA (FORMAT-SPAN () (TEXT \"a\")) (TEXT \"{py=\\\"2 3}\")))"},
	})
	checkTcs(t, testCases{
		{src: "::a::{py=2 py=3}", exp: "(BLOCK (PARA (FORMAT-SPAN ((\"py\" . \"2 3\")) (TEXT \"a\"))))"},
		{src: "::a::{.go .py}", exp: "(BLOCK (PARA (FORMAT-SPAN ((\"class\" . \"go py\")) (TEXT \"a\"))))"},
	})
}

func TestTemp(t *testing.T) {
	t.Parallel()
	checkTcs(t, testCases{
		{src: "", exp: "(BLOCK)"},
	})
}
