//-----------------------------------------------------------------------------
// Copyright (c) 2023-present Detlef Stern
//
// This file is part of zettelstore-client.
//
// Zettelstore client is licensed under the latest version of the EUPL
// (European Union Public License). Please see file LICENSE.txt for your rights
// and obligations under this license.
//
// SPDX-License-Identifier: EUPL-1.2
// SPDX-FileCopyrightText: 2023-present Detlef Stern
//-----------------------------------------------------------------------------

// Package shtml transforms a s-expr encoded zettel AST into a s-expr representation of HTML.
package shtml

import (
	"fmt"
	"net/url"
	"strconv"
	"strings"

	"t73f.de/r/sx"
	"t73f.de/r/sxwebs/sxhtml"
	"t73f.de/r/zsc/domain/meta"
	"t73f.de/r/zsc/sz"
	"t73f.de/r/zsc/webapi"
	"t73f.de/r/zsx"
)

// Evaluator will transform a s-expression that encodes the zettel AST into an s-expression
// that represents HTML.
type Evaluator struct {
	headingOffset int64
	unique        string
	noLinks       bool // true iff output must not include links

	fns     map[string]EvalFn
	minArgs map[string]int
}

// NewEvaluator creates a new Evaluator object.
func NewEvaluator(headingOffset int) *Evaluator {
	ev := &Evaluator{
		headingOffset: int64(headingOffset),

		fns:     make(map[string]EvalFn, 128),
		minArgs: make(map[string]int, 128),
	}
	ev.bindMetadata()
	ev.bindBlocks()
	ev.bindInlines()
	return ev
}

// SetUnique sets a prefix to make several HTML ids unique.
func (ev *Evaluator) SetUnique(s string) { ev.unique = s }

// IsValidName returns true, if name is a valid symbol name.
func isValidName(s string) bool { return s != "" }

// EvaluateAttributes transforms the given attributes into a HTML s-expression.
func EvaluateAttributes(a zsx.Attributes) *sx.Pair {
	if len(a) == 0 {
		return nil
	}
	plist := sx.Nil()
	keys := a.Keys()
	for i := len(keys) - 1; i >= 0; i-- {
		key := keys[i]
		if key != zsx.DefaultAttribute && isValidName(key) {
			plist = plist.Cons(sx.Cons(sxhtml.MakeSymbol(key), sx.MakeString(a[key])))
		}
	}
	return plist
}

// EvaluateMetadata into a list of HTML s-expressions.
func (ev *Evaluator) EvaluateMetadata(m *meta.Meta, env *Environment) (*sx.Pair, error) {
	result := ev.Eval(sz.GetMetaSz(m), env)
	if err := env.err; err != nil {
		return nil, err
	}
	return checkPair(result)
}

func checkPair(result sx.Object) (*sx.Pair, error) {
	if pair, isPair := sx.GetPair(result); isPair {
		return pair, nil
	}
	return nil, fmt.Errorf("evaluation does not result in a pair, but %T/%v", result, result)
}

// Evaluate a SZ list into a list of HTML s-expressions.
func (ev *Evaluator) Evaluate(lst *sx.Pair, env *Environment) (*sx.Pair, error) {
	sz.AssignIdentifier(lst)
	result := ev.Eval(lst, env)
	if err := env.err; err != nil {
		return nil, err
	}
	pair, err := checkPair(result)
	if err != nil {
		return nil, err
	}

	for i := 0; i < len(env.endnotes); i++ {
		// May extend tr.endnotes -> do not use for i := range len(...)!!!

		if env.endnotes[i].noteHx != nil {
			continue
		}

		noteHx, _ := ev.EvaluateList(env.endnotes[i].noteAST, env)
		env.endnotes[i].noteHx = noteHx
	}

	return pair, nil
}

// EvaluateList will evaluate all list elements separately and returns them as a sx.Pair list
func (ev *Evaluator) EvaluateList(lst sx.Vector, env *Environment) (*sx.Pair, error) {
	var result sx.ListBuilder
	for _, elem := range lst {
		p := ev.Eval(elem, env)
		result.Add(p)
	}
	if err := env.err; err != nil {
		return nil, err
	}
	return result.List(), nil
}

// Endnotes returns a SHTML object with all collected endnotes.
func Endnotes(env *Environment) *sx.Pair {
	if env.err != nil || len(env.endnotes) == 0 {
		return nil
	}

	var result sx.ListBuilder
	result.AddN(
		sxhtml.SymOL,
		sx.Nil().Cons(sx.Cons(sxhtml.SymAttrClass, sx.MakeString("zs-endnotes"))),
	)
	for i, fni := range env.endnotes {
		noteNum := strconv.Itoa(i + 1)
		attrs := fni.attrs.Cons(sx.Cons(sxhtml.SymAttrClass, sx.MakeString("zs-endnote"))).
			Cons(sx.Cons(sxhtml.SymAttrValue, sx.MakeString(noteNum))).
			Cons(sx.Cons(sxhtml.SymAttrID, sx.MakeString("fn:"+fni.noteID))).
			Cons(sx.Cons(sxhtml.SymAttrRole, sx.MakeString("doc-endnote")))

		backref := sx.Nil().Cons(sx.MakeString("\u21a9\ufe0e")).
			Cons(sx.Nil().
				Cons(sx.Cons(sxhtml.SymAttrClass, sx.MakeString("zs-endnote-backref"))).
				Cons(sx.Cons(sxhtml.SymAttrHref, sx.MakeString("#fnref:"+fni.noteID))).
				Cons(sx.Cons(sxhtml.SymAttrRole, sx.MakeString("doc-backlink")))).
			Cons(sxhtml.SymA)

		var li sx.ListBuilder
		li.AddN(sxhtml.SymLI, attrs)
		li.ExtendBang(fni.noteHx)
		li.AddN(sx.MakeString(" "), backref)
		result.Add(li.List())
	}
	return result.List()
}

// Environment where sz objects are evaluated to shtml objects
type Environment struct {
	err          error
	langStack    LangStack
	endnotes     []endnoteInfo
	quoteNesting uint
}
type endnoteInfo struct {
	noteID  string    // link id
	noteAST sx.Vector // Endnote as list of AST inline elements
	attrs   *sx.Pair  // attrs a-list
	noteHx  *sx.Pair  // Endnote as SxHTML
}

// MakeEnvironment builds a new evaluation environment.
func MakeEnvironment(lang string) Environment {
	return Environment{
		err:          nil,
		langStack:    NewLangStack(lang),
		endnotes:     nil,
		quoteNesting: 0,
	}
}

// GetError returns the last error found.
func (env *Environment) GetError() error { return env.err }

// Reset the environment.
func (env *Environment) Reset() {
	env.langStack.Reset()
	env.endnotes = nil
	env.quoteNesting = 0
}

// pushAttribute adds the current attributes to the environment.
func (env *Environment) pushAttributes(a zsx.Attributes) {
	if value, ok := a.Get("lang"); ok {
		env.langStack.Push(value)
	} else {
		env.langStack.Dup()
	}
}

// popAttributes removes the current attributes from the envrionment.
func (env *Environment) popAttributes() { env.langStack.Pop() }

// getLanguage returns the current language.
func (env *Environment) getLanguage() string { return env.langStack.Top() }

func (env *Environment) getQuotes() (string, string, bool) {
	qi := GetQuoteInfo(env.getLanguage())
	leftQ, rightQ := qi.GetQuotes(env.quoteNesting)
	return leftQ, rightQ, qi.GetNBSp()
}

// EvalFn is a function to be called for evaluation.
type EvalFn func(sx.Vector, *Environment) sx.Object

func (ev *Evaluator) bind(sym *sx.Symbol, minArgs int, fn EvalFn) {
	symVal := sym.GetValue()
	ev.fns[symVal] = fn
	if minArgs > 0 {
		ev.minArgs[symVal] = minArgs
	}
}

// ResolveBinding returns the function bound to the given name.
func (ev *Evaluator) ResolveBinding(sym *sx.Symbol) EvalFn {
	if fn, found := ev.fns[sym.GetValue()]; found {
		return fn
	}
	return nil
}

// Rebind overwrites a binding, but leaves the minimum number of arguments intact.
func (ev *Evaluator) Rebind(sym *sx.Symbol, fn EvalFn) {
	symVal := sym.GetValue()
	if _, found := ev.fns[symVal]; !found {
		panic(sym)
	}
	ev.fns[symVal] = fn
}

func (ev *Evaluator) bindMetadata() {
	ev.bind(sz.SymMeta, 0, ev.evalList)
	evalMetaString := func(args sx.Vector, env *Environment) sx.Object {
		return ev.evalMetaString(args[0], getString(args[1], env).GetValue(), env)
	}
	ev.bind(sz.SymTypeCredential, 2, evalMetaString)
	ev.bind(sz.SymTypeEmpty, 2, evalMetaString)
	ev.bind(sz.SymTypeID, 2, evalMetaString)
	ev.bind(sz.SymTypeNumber, 2, evalMetaString)
	ev.bind(sz.SymTypeString, 2, evalMetaString)
	ev.bind(sz.SymTypeTimestamp, 2, evalMetaString)
	ev.bind(sz.SymTypeURL, 2, evalMetaString)
	ev.bind(sz.SymTypeWord, 2, evalMetaString)

	evalMetaSet := func(args sx.Vector, env *Environment) sx.Object {
		var sb strings.Builder
		for obj := range getList(args[1], env).Values() {
			sb.WriteByte(' ')
			sb.WriteString(getString(obj, env).GetValue())
		}
		s := sb.String()
		if len(s) > 0 {
			s = s[1:]
		}
		return ev.evalMetaString(args[0], s, env)
	}
	ev.bind(sz.SymTypeIDSet, 2, evalMetaSet)
	ev.bind(sz.SymTypeTagSet, 2, evalMetaSet)
}

func (ev *Evaluator) evalMetaString(nameObj sx.Object, content string, env *Environment) sx.Object {
	if env.err == nil {
		if nameSym, isSymbol := sx.GetSymbol(nameObj); isSymbol {
			a := make(zsx.Attributes, 2).
				Set("name", nameSym.GetValue()).
				Set("content", content)
			return ev.EvaluateAttributesMeta(a)
		}
		env.err = fmt.Errorf("%v/%T is not a symbol", nameObj, nameObj)
	}
	return sx.Nil()
}

// EvaluateAttributesMeta returns HTML meta object for an attribute.
func (ev *Evaluator) EvaluateAttributesMeta(a zsx.Attributes) *sx.Pair {
	return sx.Nil().Cons(EvaluateAttributes(a)).Cons(sxhtml.SymMeta)
}

func (ev *Evaluator) bindBlocks() {
	ev.bind(zsx.SymBlock, 0, ev.evalList)
	ev.bind(zsx.SymPara, 0, func(args sx.Vector, env *Environment) sx.Object {
		if sl := ev.evalSlice(args, env); sl != nil {
			return sl.Cons(sxhtml.SymP)
		}
		return nil
	})
	ev.bind(zsx.SymHeading, 3, func(args sx.Vector, env *Environment) sx.Object {
		nLevel := getInt64(args[1], env)
		if nLevel <= 0 {
			env.err = fmt.Errorf("%v is a negative heading level", nLevel)
			return sx.Nil()
		}
		hLevel := nLevel + ev.headingOffset
		if hLevel > 6 {
			env.err = fmt.Errorf("%v is a too large heading level", hLevel)
			return sx.Nil()
		}
		sLevel := strconv.FormatInt(hLevel, 10)
		headingSymbol := sxhtml.MakeSymbol("h" + sLevel)

		a := GetAttributes(args[0], env)
		if headingID, found := a[zsx.SymSpecialID.GetValue()]; found {
			delete(a, zsx.SymSpecialID.GetValue())
			a[sxhtml.SymAttrID.GetValue()] = headingID + ev.unique
		}

		if result, _ := ev.EvaluateList(args[2:], env); result != nil {
			if len(a) > 0 {
				result = result.Cons(EvaluateAttributes(a))
			}
			return result.Cons(headingSymbol)
		}
		return sx.MakeList(headingSymbol, sx.MakeString("<MISSING TEXT>"))
	})
	ev.bind(zsx.SymThematic, 0, func(args sx.Vector, env *Environment) sx.Object {
		result := sx.Nil()
		if len(args) > 0 {
			if attrList := getList(args[0], env); attrList != nil {
				result = result.Cons(EvaluateAttributes(zsx.GetAttributes(attrList)))
			}
		}
		return result.Cons(sxhtml.SymHR)
	})

	ev.bind(zsx.SymListOrdered, 1, ev.makeListFn(sxhtml.SymOL))
	ev.bind(zsx.SymListUnordered, 1, ev.makeListFn(sxhtml.SymUL))
	ev.bind(zsx.SymListQuote, 1, func(args sx.Vector, env *Environment) sx.Object {
		if len(args) == 1 {
			return sx.Nil()
		}
		var result sx.ListBuilder
		result.Add(sxhtml.SymBLOCKQUOTE)
		addAttribute(&result, args[0], env)
		isCompact := isCompactList(args[1:])
		for _, elem := range args[1:] {
			_, elements := zsx.GetListItem(elem.(*sx.Pair))
			if quote, isPair := sx.GetPair(ev.makeCompactItem(isCompact, elements, env)); isPair {
				result.Add(quote.Cons(sxhtml.SymListSplice))
			}
		}
		return result.List()
	})

	ev.bind(zsx.SymDescription, 1, func(args sx.Vector, env *Environment) sx.Object {
		if len(args) == 1 {
			return sx.Nil()
		}
		var result sx.ListBuilder
		result.Add(sxhtml.SymDL)
		addAttribute(&result, args[0], env)
		for pos := 1; pos < len(args); pos++ {
			result.Add(ev.Eval(args[pos], env)) // Term
			pos++
			if pos >= len(args) {
				break
			}
			if p, isPair := sx.GetPair(ev.Eval(args[pos], env)); isPair {
				for entry := range p.Values() {
					result.Add(entry)
				}
			}
		}
		return result.List()
	})
	ev.bind(zsx.SymTerm, 1, func(args sx.Vector, env *Environment) sx.Object {
		var result sx.ListBuilder
		result.Add(sxhtml.SymDT)
		addAttribute(&result, args[0], env)
		for pos := 1; pos < len(args); pos++ {
			elem := ev.Eval(args[pos], env)
			result.Add(elem)
		}
		return result.List()
	})
	ev.bind(zsx.SymDetail, 0, ev.evalList)
	ev.bind(zsx.SymEntry, 1, func(args sx.Vector, env *Environment) sx.Object {
		var result sx.ListBuilder
		result.Add(sxhtml.SymDD)
		addAttribute(&result, args[0], env)
		for pos := 1; pos < len(args); pos++ {
			elem := ev.Eval(args[pos], env)
			result.Add(elem)
		}
		return result.List()
	})

	ev.bind(zsx.SymTable, 2, func(args sx.Vector, env *Environment) sx.Object {
		thead := sx.Nil()
		if header := getList(args[1], env); !sx.IsNil(header) {
			thead = sx.Nil().Cons(ev.evalTableRow(sxhtml.SymTH, header, env)).Cons(sxhtml.SymTHEAD)
		}

		var tbody sx.ListBuilder
		if len(args) > 2 {
			tbody.Add(sxhtml.SymTBODY)
			for _, row := range args[2:] {
				tbody.Add(ev.evalTableRow(sxhtml.SymTD, getList(row, env), env))
			}
		}

		table := sx.Nil()
		if !tbody.IsEmpty() {
			table = table.Cons(tbody.List())
		}
		if thead != nil {
			table = table.Cons(thead)
		}
		if table == nil {
			return sx.Nil()
		}
		return table.Cons(sxhtml.SymTABLE)
	})
	ev.bind(zsx.SymCell, 1, func(args sx.Vector, env *Environment) sx.Object {
		tdata := ev.evalSlice(args[1:], env)
		pattrs := getList(args[0], env)
		if alignPairs := pattrs.Assoc(zsx.SymAttrAlign); alignPairs != nil {
			if salign, isString := sx.GetString(alignPairs.Cdr()); isString {
				a := zsx.GetAttributes(pattrs.RemoveAssoc(zsx.SymAttrAlign))
				// Since in Sz there are attributes of align:center|left|right, we can reuse the values.
				a = a.AddClass(salign.GetValue())
				tdata = tdata.Cons(EvaluateAttributes(a))
			}
		}
		return tdata
	})

	ev.bind(zsx.SymRegionBlock, 2, ev.makeRegionFn(sxhtml.SymDIV, true))
	ev.bind(zsx.SymRegionQuote, 2, ev.makeRegionFn(sxhtml.SymBLOCKQUOTE, false))
	ev.bind(zsx.SymRegionVerse, 2, ev.makeRegionFn(sxhtml.SymDIV, false))

	ev.bind(zsx.SymVerbatimComment, 1, func(args sx.Vector, env *Environment) sx.Object {
		if GetAttributes(args[0], env).HasDefault() {
			if len(args) > 1 {
				if s := getString(args[1], env); s.GetValue() != "" {
					return sx.Nil().Cons(s).Cons(sxhtml.SymBlockComment)
				}
			}
		}
		return nil
	})
	ev.bind(zsx.SymVerbatimEval, 2, func(args sx.Vector, env *Environment) sx.Object {
		return evalVerbatim(GetAttributes(args[0], env).AddClass("zs-eval"), getString(args[1], env))
	})
	ev.bind(zsx.SymVerbatimHTML, 2, ev.evalHTML)
	ev.bind(zsx.SymVerbatimMath, 2, func(args sx.Vector, env *Environment) sx.Object {
		return evalVerbatim(GetAttributes(args[0], env).AddClass("zs-math"), getString(args[1], env))
	})
	ev.bind(zsx.SymVerbatimCode, 2, func(args sx.Vector, env *Environment) sx.Object {
		a := GetAttributes(args[0], env)
		content := getString(args[1], env)
		if a.HasDefault() {
			content = sx.MakeString(visibleReplacer.Replace(content.GetValue()))
		}
		return evalVerbatim(a, content)
	})
	ev.bind(zsx.SymVerbatimZettel, 0, nilFn)
	ev.bind(zsx.SymBLOB, 3, func(args sx.Vector, env *Environment) sx.Object {
		a := GetAttributes(args[0], env)
		return evalBLOB(a, ev.evalSlice(args[3:], env), getString(args[1], env), getString(args[2], env))
	})
	ev.bind(zsx.SymTransclude, 2, func(args sx.Vector, env *Environment) sx.Object {
		if refSym, refValue := GetReference(args[1], env); refSym != nil {
			if refSym.IsEqualSymbol(zsx.SymRefStateExternal) {
				a := GetAttributes(args[0], env).Set("src", refValue).AddClass("external")
				// TODO: if len(args) > 2, add "alt" attr based on args[2:], as in SymEmbed
				return sx.Nil().Cons(sx.Nil().Cons(EvaluateAttributes(a)).Cons(sxhtml.SymIMG)).Cons(sxhtml.SymP)
			}
			return sx.MakeList(
				sxhtml.SymInlineComment,
				sx.MakeString("transclude"),
				refSym,
				sx.MakeString("->"),
				sx.MakeString(refValue),
			)
		}
		return ev.evalSlice(args, env)
	})
}

func (ev *Evaluator) makeListFn(sym *sx.Symbol) EvalFn {
	return func(args sx.Vector, env *Environment) sx.Object {
		var result sx.ListBuilder
		result.Add(sym)
		addAttribute(&result, args[0], env)
		if len(args) > 1 {
			isCompact := isCompactList(args[1:])
			for _, elem := range args[1:] {
				attrs, elements := zsx.GetListItem(elem.(*sx.Pair))
				var itemLb sx.ListBuilder
				itemLb.Add(sxhtml.SymLI)
				if att := EvaluateAttributes(GetAttributes(attrs, env)); att != nil {
					itemLb.Add(att)
				}
				if res, isPair := sx.GetPair(ev.makeCompactItem(isCompact, elements, env)); isPair {
					itemLb.ExtendBang(res)
				}
				result.Add(itemLb.List())
			}
		}
		return result.List()
	}
}
func isCompactList(elems sx.Vector) bool {
	for _, elem := range elems {
		item, isPair := sx.GetPair(elem)
		if !isPair {
			return false
		}
		if !zsx.SymListItem.IsEqual(item.Car()) {
			return false
		}
		item = item.Tail().Tail()
		if item.Tail() != nil { // more than two elements -> multiple paragraphs in item
			return false
		}
		head := item.Head()
		if !zsx.SymPara.IsEqual(head.Car()) {
			return false
		}
	}
	return true
}
func (ev *Evaluator) makeCompactItem(isCompact bool, elements *sx.Pair, env *Environment) sx.Object {
	if isCompact {
		return ev.Eval(zsx.MakeInlineList(elements.Head().Tail()), env)
	}
	return ev.Eval(zsx.MakeBlockList(elements), env)
}

func (ev *Evaluator) evalTableRow(sym *sx.Symbol, row *sx.Pair, env *Environment) *sx.Pair {
	if row == nil {
		return nil
	}
	var htmlRow sx.ListBuilder
	htmlRow.Add(sxhtml.SymTR)
	_, cells := zsx.GetRow(row)
	for obj := range cells.Values() {
		htmlRow.Add(sx.Cons(sym, ev.Eval(obj, env)))
	}
	return htmlRow.List()
}

func (ev *Evaluator) makeRegionFn(sym *sx.Symbol, genericToClass bool) EvalFn {
	return func(args sx.Vector, env *Environment) sx.Object {
		a := GetAttributes(args[0], env)
		env.pushAttributes(a)
		defer env.popAttributes()
		if genericToClass {
			if val, found := a.Get(""); found {
				a = a.Remove("").AddClass(val)
			}
		}
		var result sx.ListBuilder
		result.Add(sym)
		if len(a) > 0 {
			result.Add(EvaluateAttributes(a))
		}
		if region, isPair := sx.GetPair(args[1]); isPair {
			if evalRegion := ev.EvalPairList(region, env); evalRegion != nil {
				result.ExtendBang(evalRegion)
			}
		}
		if len(args) > 2 {
			if cite, _ := ev.EvaluateList(args[2:], env); cite != nil {
				result.Add(cite.Cons(sxhtml.SymCITE))
			}
		}
		return result.List()
	}
}

func evalVerbatim(a zsx.Attributes, s sx.String) sx.Object {
	a = setProgLang(a)
	code := sx.Nil().Cons(s)
	if al := EvaluateAttributes(a); al != nil {
		code = code.Cons(al)
	}
	code = code.Cons(sxhtml.SymCODE)
	return sx.Nil().Cons(code).Cons(sxhtml.SymPRE)
}

func (ev *Evaluator) bindInlines() {
	ev.bind(zsx.SymInline, 0, ev.evalList)
	ev.bind(zsx.SymText, 1, func(args sx.Vector, env *Environment) sx.Object { return getString(args[0], env) })
	ev.bind(zsx.SymSoft, 0, func(sx.Vector, *Environment) sx.Object { return sx.MakeString(" ") })
	ev.bind(zsx.SymHard, 0, func(sx.Vector, *Environment) sx.Object { return sx.Nil().Cons(sxhtml.SymBR) })

	ev.bind(zsx.SymLink, 2, func(args sx.Vector, env *Environment) sx.Object {
		a := GetAttributes(args[0], env)
		env.pushAttributes(a)
		defer env.popAttributes()
		refSym, refValue := GetReference(args[1], env)
		switch refSym {
		case sz.SymRefStateZettel, zsx.SymRefStateSelf, sz.SymRefStateFound, zsx.SymRefStateHosted, sz.SymRefStateBased:
			return ev.evalLink(a.Set("href", refValue), refValue, args[2:], env)

		case zsx.SymRefStateExternal:
			return ev.evalLink(a.Set("href", refValue).Add("rel", "external"), refValue, args[2:], env)

		case sz.SymRefStateQuery:
			query := "?" + webapi.QueryKeyQuery + "=" + url.QueryEscape(refValue)
			return ev.evalLink(a.Set("href", query), refValue, args[2:], env)

		case sz.SymRefStateBroken:
			return ev.evalLink(a.AddClass("broken"), refValue, args[2:], env)
		}

		// sz.SymRefStateInvalid or unknown
		var inline *sx.Pair
		if len(args) > 2 {
			inline = ev.evalSlice(args[2:], env)
		}
		if inline == nil {
			inline = sx.Nil().Cons(sx.MakeString(refValue))
		}
		return inline.Cons(sxhtml.SymSPAN)
	})

	ev.bind(zsx.SymEmbed, 3, func(args sx.Vector, env *Environment) sx.Object {
		_, refValue := GetReference(args[1], env)
		a := GetAttributes(args[0], env).Set("src", refValue)
		if len(args) > 3 {
			var sb strings.Builder
			flattenText(&sb, sx.MakeList(args[3:]...))
			if d := sb.String(); d != "" {
				a = a.Set("alt", d)
			}
		}
		return sx.MakeList(sxhtml.SymIMG, EvaluateAttributes(a))
	})
	ev.bind(zsx.SymEmbedBLOB, 3, func(args sx.Vector, env *Environment) sx.Object {
		a, syntax, data := GetAttributes(args[0], env), getString(args[1], env), getString(args[2], env)
		summary, hasSummary := a.Get(meta.KeySummary)
		if !hasSummary {
			summary = ""
		}
		return evalBLOB(
			a,
			sx.MakeList(sxhtml.SymListSplice, sx.MakeString(summary)),
			syntax,
			data,
		)
	})

	ev.bind(zsx.SymCite, 2, func(args sx.Vector, env *Environment) sx.Object {
		a := GetAttributes(args[0], env)
		env.pushAttributes(a)
		defer env.popAttributes()
		var result *sx.Pair
		if key := getString(args[1], env); key.GetValue() != "" {
			if len(args) > 2 {
				if sl := ev.evalSlice(args[2:], env); sl != nil {
					result = sl.Cons(sx.MakeString(", "))
				}
			}
			result = result.Cons(key)
		}
		if len(a) > 0 {
			result = result.Cons(EvaluateAttributes(a))
		}
		if result == nil {
			return nil
		}
		return result.Cons(sxhtml.SymSPAN)
	})
	ev.bind(zsx.SymMark, 2, func(args sx.Vector, env *Environment) sx.Object {
		result := ev.evalSlice(args[2:], env)
		if !ev.noLinks {
			a := GetAttributes(args[0], env)
			if markID, found := a[zsx.SymSpecialID.GetValue()]; found {
				delete(a, zsx.SymSpecialID.GetValue())
				a[sxhtml.SymAttrID.GetValue()] = markID + ev.unique
			}
			return result.Cons(EvaluateAttributes(a)).Cons(sxhtml.SymA)
		}
		if result != nil {
			return result.Cons(sxhtml.SymSPAN)
		}
		return nil
	})
	ev.bind(zsx.SymEndnote, 1, func(args sx.Vector, env *Environment) sx.Object {
		a := GetAttributes(args[0], env)
		env.pushAttributes(a)
		defer env.popAttributes()
		attrPlist := sx.Nil()
		if len(a) > 0 {
			if attrs := EvaluateAttributes(a); attrs != nil {
				attrPlist = attrs.Tail()
			}
		}

		noteNum := strconv.Itoa(len(env.endnotes) + 1)
		noteID := ev.unique + noteNum
		env.endnotes = append(env.endnotes, endnoteInfo{
			noteID: noteID, noteAST: args[1:], noteHx: nil, attrs: attrPlist})
		hrefAttr := sx.Nil().Cons(sx.Cons(sxhtml.SymAttrRole, sx.MakeString("doc-noteref"))).
			Cons(sx.Cons(sxhtml.SymAttrHref, sx.MakeString("#fn:"+noteID))).
			Cons(sx.Cons(sxhtml.SymAttrClass, sx.MakeString("zs-noteref")))
		href := sx.Nil().Cons(sx.MakeString(noteNum)).Cons(hrefAttr).Cons(sxhtml.SymA)
		supAttr := sx.Nil().Cons(sx.Cons(sxhtml.SymAttrID, sx.MakeString("fnref:"+noteID)))
		return sx.Nil().Cons(href).Cons(supAttr).Cons(sxhtml.SymSUP)
	})

	ev.bind(zsx.SymFormatDelete, 1, ev.makeFormatFn(sxhtml.SymDEL))
	ev.bind(zsx.SymFormatEmph, 1, ev.makeFormatFn(sxhtml.SymEM))
	ev.bind(zsx.SymFormatInsert, 1, ev.makeFormatFn(sxhtml.SymINS))
	ev.bind(zsx.SymFormatMark, 1, ev.makeFormatFn(sxhtml.SymMARK))
	ev.bind(zsx.SymFormatQuote, 1, ev.evalQuote)
	ev.bind(zsx.SymFormatSpan, 1, ev.makeFormatFn(sxhtml.SymSPAN))
	ev.bind(zsx.SymFormatStrong, 1, ev.makeFormatFn(sxhtml.SymSTRONG))
	ev.bind(zsx.SymFormatSub, 1, ev.makeFormatFn(sxhtml.SymSUB))
	ev.bind(zsx.SymFormatSuper, 1, ev.makeFormatFn(sxhtml.SymSUP))

	ev.bind(zsx.SymLiteralComment, 1, func(args sx.Vector, env *Environment) sx.Object {
		if GetAttributes(args[0], env).HasDefault() {
			if len(args) > 1 {
				if s := getString(ev.Eval(args[1], env), env); s.GetValue() != "" {
					return sx.Nil().Cons(s).Cons(sxhtml.SymInlineComment)
				}
			}
		}
		return sx.Nil()
	})
	ev.bind(zsx.SymLiteralInput, 2, func(args sx.Vector, env *Environment) sx.Object {
		return evalLiteral(args, nil, sxhtml.SymKBD, env)
	})
	ev.bind(zsx.SymLiteralMath, 2, func(args sx.Vector, env *Environment) sx.Object {
		a := GetAttributes(args[0], env).AddClass("zs-math")
		return evalLiteral(args, a, sxhtml.SymCODE, env)
	})
	ev.bind(zsx.SymLiteralOutput, 2, func(args sx.Vector, env *Environment) sx.Object {
		return evalLiteral(args, nil, sxhtml.SymSAMP, env)
	})
	ev.bind(zsx.SymLiteralCode, 2, func(args sx.Vector, env *Environment) sx.Object {
		return evalLiteral(args, nil, sxhtml.SymCODE, env)
	})
}

func (ev *Evaluator) makeFormatFn(sym *sx.Symbol) EvalFn {
	return func(args sx.Vector, env *Environment) sx.Object {
		a := GetAttributes(args[0], env)
		env.pushAttributes(a)
		defer env.popAttributes()
		if val, hasClass := a.Get(""); hasClass {
			a = a.Remove("").AddClass(val)
		}
		res := ev.evalSlice(args[1:], env)
		if len(a) > 0 {
			res = res.Cons(EvaluateAttributes(a))
		}
		if res != nil {
			return res.Cons(sym)
		}
		return nil
	}
}

func (ev *Evaluator) evalQuote(args sx.Vector, env *Environment) sx.Object {
	a := GetAttributes(args[0], env)
	env.pushAttributes(a)
	defer env.popAttributes()

	if val, hasClass := a.Get(""); hasClass {
		a = a.Remove("").AddClass(val)
	}
	leftQ, rightQ, withNbsp := env.getQuotes()

	env.quoteNesting++
	res := ev.evalSlice(args[1:], env)
	env.quoteNesting--

	lastPair := res.LastPair()
	if lastPair.IsNil() {
		res = sx.Cons(sx.MakeList(sxhtml.SymNoEscape, sx.MakeString(leftQ), sx.MakeString(rightQ)), sx.Nil())
	} else {
		if withNbsp {
			lastPair.AppendBang(sx.MakeList(sxhtml.SymNoEscape, sx.MakeString("&nbsp;"), sx.MakeString(rightQ)))
			res = res.Cons(sx.MakeList(sxhtml.SymNoEscape, sx.MakeString(leftQ), sx.MakeString("&nbsp;")))
		} else {
			lastPair.AppendBang(sx.MakeList(sxhtml.SymNoEscape, sx.MakeString(rightQ)))
			res = res.Cons(sx.MakeList(sxhtml.SymNoEscape, sx.MakeString(leftQ)))
		}
	}
	if len(a) > 0 {
		res = res.Cons(EvaluateAttributes(a))
		return res.Cons(sxhtml.SymSPAN)
	}
	if res != nil {
		return res.Cons(sxhtml.SymListSplice)
	}
	return nil
}

var visibleReplacer = strings.NewReplacer(" ", "\u2423")

func evalLiteral(args sx.Vector, a zsx.Attributes, sym *sx.Symbol, env *Environment) sx.Object {
	if a == nil {
		a = GetAttributes(args[0], env)
	}
	a = setProgLang(a)
	literal := getString(args[1], env).GetValue()
	if a.HasDefault() {
		a = a.RemoveDefault()
		literal = visibleReplacer.Replace(literal)
	}
	res := sx.Nil().Cons(sx.MakeString(literal))
	if len(a) > 0 {
		res = res.Cons(EvaluateAttributes(a))
	}
	return res.Cons(sym)
}
func setProgLang(a zsx.Attributes) zsx.Attributes {
	if val, found := a.Get(""); found {
		a = a.AddClass("language-" + val).Remove("")
	}
	return a
}

func (ev *Evaluator) evalHTML(args sx.Vector, env *Environment) sx.Object {
	if s := getString(ev.Eval(args[1], env), env); s.GetValue() != "" && IsSafe(s.GetValue()) {
		return sx.Nil().Cons(s).Cons(sxhtml.SymNoEscape)
	}
	return nil
}

func evalBLOB(a zsx.Attributes, description *sx.Pair, syntax, data sx.String) sx.Object {
	if data.GetValue() == "" {
		return sx.Nil()
	}
	switch syntax.GetValue() {
	case "":
		return sx.Nil()
	case meta.ValueSyntaxSVG:
		return sx.Nil().Cons(sx.Nil().Cons(data).Cons(sxhtml.SymNoEscape)).Cons(sxhtml.SymP)
	default:
		a = a.Add("src", "data:image/"+syntax.GetValue()+";base64,"+data.GetValue())
		var sb strings.Builder
		flattenText(&sb, description)
		if d := sb.String(); d != "" {
			a = a.Add("alt", d)
		}
		return sx.Nil().Cons(sx.Nil().Cons(EvaluateAttributes(a)).Cons(sxhtml.SymIMG)).Cons(sxhtml.SymP)
	}
}

func flattenText(sb *strings.Builder, lst *sx.Pair) {
	for elem := range lst.Values() {
		switch obj := elem.(type) {
		case sx.String:
			sb.WriteString(obj.GetValue())
		case *sx.Pair:
			flattenText(sb, obj)
		}
	}
}

func (ev *Evaluator) evalList(args sx.Vector, env *Environment) sx.Object {
	return ev.evalSlice(args, env)
}
func nilFn(sx.Vector, *Environment) sx.Object { return sx.Nil() }

// Eval evaluates an object in an environment.
func (ev *Evaluator) Eval(obj sx.Object, env *Environment) sx.Object {
	if env.err != nil {
		return sx.Nil()
	}
	if sx.IsNil(obj) {
		return obj
	}
	lst, isLst := sx.GetPair(obj)
	if !isLst {
		return obj
	}
	sym := zsx.NodeSymbol(lst)
	if sym == nil {
		env.err = fmt.Errorf("symbol expected, but got %T/%v", lst.Car(), lst.Car())
		return sx.Nil()
	}
	symVal := sym.GetValue()
	fn, found := ev.fns[symVal]
	if !found {
		env.err = fmt.Errorf("symbol %q not bound", sym)
		return sx.Nil()
	}
	var args sx.Vector
	for cdr := lst.Cdr(); !sx.IsNil(cdr); {
		pair, isPair := sx.GetPair(cdr)
		if !isPair {
			break
		}
		args = append(args, pair.Car())
		cdr = pair.Cdr()
	}
	if minArgs, hasMinArgs := ev.minArgs[symVal]; hasMinArgs {
		if minArgs > len(args) {
			env.err = fmt.Errorf("%v needs at least %d arguments, but got only %d", sym, minArgs, len(args))
			return sx.Nil()
		}
	}
	result := fn(args, env)
	if env.err != nil {
		return sx.Nil()
	}
	return result
}

func (ev *Evaluator) evalSlice(args sx.Vector, env *Environment) *sx.Pair {
	var result sx.ListBuilder
	for _, arg := range args {
		elem := ev.Eval(arg, env)
		result.Add(elem)
	}
	if env.err == nil {
		return result.List()
	}
	return nil
}

// EvalPairList evaluates a list of lists.
func (ev *Evaluator) EvalPairList(pair *sx.Pair, env *Environment) *sx.Pair {
	var result sx.ListBuilder
	for obj := range pair.Values() {
		elem := ev.Eval(obj, env)
		result.Add(elem)
	}
	if env.err == nil {
		return result.List()
	}
	return nil
}

func (ev *Evaluator) evalLink(a zsx.Attributes, refValue string, inline sx.Vector, env *Environment) sx.Object {
	result := ev.evalSlice(inline, env)
	if result == nil {
		result = sx.Nil().Cons(sx.MakeString(refValue))
	}
	if ev.noLinks {
		return result.Cons(sxhtml.SymSPAN)
	}
	return result.Cons(EvaluateAttributes(a)).Cons(sxhtml.SymA)
}

func getString(val sx.Object, env *Environment) sx.String {
	if env.err == nil {
		if s, ok := sx.GetString(val); ok {
			return s
		}
		env.err = fmt.Errorf("%v/%T is not a string", val, val)
	}
	return sx.MakeString("")
}
func getList(val sx.Object, env *Environment) *sx.Pair {
	if env.err == nil {
		if res, isPair := sx.GetPair(val); isPair {
			return res
		}
		env.err = fmt.Errorf("%v/%T is not a list", val, val)
	}
	return nil
}
func getInt64(val sx.Object, env *Environment) int64 {
	if env.err != nil {
		return -1017
	}
	if num, ok := sx.GetNumber(val); ok {
		return int64(num.(sx.Int64))
	}
	env.err = fmt.Errorf("%v/%T is not a number", val, val)
	return -1017
}

// GetAttributes evaluates the given arg in the given environment and returns
// the contained attributes.
func GetAttributes(arg sx.Object, env *Environment) zsx.Attributes {
	return zsx.GetAttributes(getList(arg, env))
}

func addAttribute(lb *sx.ListBuilder, obj sx.Object, env *Environment) {
	if attrs := EvaluateAttributes(GetAttributes(obj, env)); attrs != nil {
		lb.Add(attrs)
	}
}

// GetReference returns the reference symbol and the reference value of a reference pair.
func GetReference(val sx.Object, env *Environment) (*sx.Symbol, string) {
	if env.err == nil {
		if p := getList(val, env); env.err == nil {
			sym, val := zsx.GetReference(p)
			if sym != nil {
				return sym, val
			}
			env.err = fmt.Errorf("%v/%T is not a reference", val, val)
		}
	}
	return nil, ""
}

var unsafeSnippets = []string{
	"<script", "</script",
	"<iframe", "</iframe",
}

// IsSafe returns true if the given string does not contain unsafe HTML elements.
func IsSafe(s string) bool {
	lower := strings.ToLower(s)
	for _, snippet := range unsafeSnippets {
		if strings.Contains(lower, snippet) {
			return false
		}
	}
	return true
}
