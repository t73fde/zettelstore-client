//-----------------------------------------------------------------------------
// Copyright (c) 2026-present Detlef Stern
//
// This file is part of zettelstore-client.
//
// Zettelstore Client is licensed under the latest version of the EUPL
// (European Union Public License). Please see file LICENSE.txt for your rights
// and obligations under this license.
//
// SPDX-License-Identifier: EUPL-1.2
// SPDX-FileCopyrightText: 2026-present Detlef Stern
//-----------------------------------------------------------------------------

package meta_test

import (
	"fmt"
	"testing"
	"time"

	"t73f.de/r/zsc/domain/meta"
)

var timestampCases = []struct {
	val   string
	valid bool
}{
	// lengths
	{"", false}, {"2", false}, {"202", false},
	{"2026", true}, {"20261", false},
	{"202612", true}, {"2026121", false},
	{"20261210", true}, {"2026121012", true},
	{"202612101234", true}, {"20261210123456", true},
	{"202612101234567", false},
	// non-digits
	{"    ", false}, {"20 6", false}, {"2026-12", false}, {"20261210T12", false},
	// month
	{"202600", false}, {"202601", true}, {"202612", true}, {"202613", false},
	// day
	{"20260100", false}, {"20260131", true}, {"20260132", false},
	{"20260430", true}, {"20260431", false},
	{"20260229", false}, {"20240229", true},
	{"19000229", false}, {"20000229", true},
	// hour, minute, second
	{"2026121023", true}, {"2026121024", false},
	{"202612101059", true}, {"202612101060", false},
	{"20261210105959", true}, {"20261210105960", false},
	// year bounds
	{"0000", true}, {"00000101000000", true}, {"99991231235959", true},
}

func TestIsTimestamp(t *testing.T) {
	t.Parallel()
	for _, tc := range timestampCases {
		if got := meta.IsTimestamp(tc.val); got != tc.valid {
			t.Errorf("IsTimestamp(%q) == %v, but expected %v", tc.val, got, tc.valid)
		}
		if got := meta.Value(tc.val).IsTimestamp(); got != tc.valid {
			t.Errorf("Value(%q).IsTimestamp() == %v, but expected %v", tc.val, got, tc.valid)
		}
	}
}

func TestAsTimeValidity(t *testing.T) {
	t.Parallel()
	for _, tc := range timestampCases {
		if _, got := meta.Value(tc.val).AsTime(); got != tc.valid {
			t.Errorf("Value(%q).AsTime() returned %v, but expected %v", tc.val, got, tc.valid)
		}
	}
}

func TestAsTime(t *testing.T) {
	t.Parallel()
	testcases := []struct {
		val string
		exp time.Time
	}{
		{"2026", time.Date(2026, time.January, 1, 0, 0, 0, 0, time.Local)},
		{"202612", time.Date(2026, time.December, 1, 0, 0, 0, 0, time.Local)},
		{"20261210", time.Date(2026, time.December, 10, 0, 0, 0, 0, time.Local)},
		{"2026121009", time.Date(2026, time.December, 10, 9, 0, 0, 0, time.Local)},
		{"202612100930", time.Date(2026, time.December, 10, 9, 30, 0, 0, time.Local)},
		{"20261210093045", time.Date(2026, time.December, 10, 9, 30, 45, 0, time.Local)},
	}
	for _, tc := range testcases {
		got, ok := meta.Value(tc.val).AsTime()
		if !ok {
			t.Errorf("Value(%q).AsTime() failed", tc.val)
			continue
		}
		if !got.Equal(tc.exp) {
			t.Errorf("Value(%q).AsTime() == %v, but expected %v", tc.val, got, tc.exp)
		}
		if loc := got.Location(); loc != time.Local {
			t.Errorf("Value(%q).AsTime() is located in %v, but expected %v", tc.val, loc, time.Local)
		}
	}
	if got, ok := meta.Value("20261").AsTime(); ok || !got.IsZero() {
		t.Errorf("Value(\"20261\").AsTime() == %v, %v, but expected the zero time and false", got, ok)
	}
}

func TestIsTimestampWithTime(t *testing.T) {
	t.Parallel()
	for year := 1896; year <= 2104; year++ {
		for month := 1; month <= 12; month++ {
			for day := 1; day <= 31; day++ {
				val := fmt.Sprintf("%04d%02d%02d", year, month, day)
				exp := time.Date(year, time.Month(month), day, 0, 0, 0, 0, time.Local).Day() == day
				if got := meta.IsTimestamp(val); got != exp {
					t.Errorf("IsTimestamp(%q) == %v, but expected %v", val, got, exp)
				}
			}
		}
	}
}

func FuzzTimestamp(f *testing.F) {
	for _, tc := range timestampCases {
		f.Add(tc.val)
	}
	f.Fuzz(func(t *testing.T, val string) {
		isTS := meta.IsTimestamp(val)
		if _, asTime := meta.Value(val).AsTime(); isTS != asTime {
			t.Errorf("IsTimestamp(%q) == %v, but AsTime reported %v", val, isTS, asTime)
		}
	})
}
