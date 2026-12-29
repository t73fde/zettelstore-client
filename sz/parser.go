//-----------------------------------------------------------------------------
// Copyright (c) 2024-present Detlef Stern
//
// This file is part of zettelstore-client.
//
// Zettelstore client is licensed under the latest version of the EUPL
// (European Union Public License). Please see file LICENSE.txt for your rights
// and obligations under this license.
//
// SPDX-License-Identifier: EUPL-1.2
// SPDX-FileCopyrightText: 2024-present Detlef Stern
//-----------------------------------------------------------------------------

package sz

import (
	"t73f.de/r/sx"
	"t73f.de/r/zsc/domain/meta"
	"t73f.de/r/zsx"
	"t73f.de/r/zsx/input"
)

// --- Contains some simple parsers

// ---- Some plain text syntaxes

// ParsePlainBlock parses the block as verbatim plain text with the given syntax.
func ParsePlainBlock(inp *input.Input, syntax string) *sx.Pair {
	return parseVerbatimBlock(inp, syntax, zsx.SymVerbatimCode)
}

// ParseHTMLBlock parses the block as verbatim HTML text.
func ParseHTMLBlock(inp *input.Input) *sx.Pair {
	return parseVerbatimBlock(inp, meta.ValueSyntaxHTML, zsx.SymVerbatimHTML)
}

func parseVerbatimBlock(inp *input.Input, syntax string, sym *sx.Symbol) *sx.Pair {
	return zsx.MakeBlock(zsx.MakeVerbatim(
		sym,
		sx.MakeList(sx.Cons(sx.MakeString(""), sx.MakeString(syntax))),
		string(inp.ScanLineContent()),
	))
}
