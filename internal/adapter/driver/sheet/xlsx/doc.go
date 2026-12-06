// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Package documentation for xlsx.

/*
Package xlsx reads an Office Open XML workbook into tabs of typed cells.

Enough of the format for a spreadsheet somebody keeps by hand: every
worksheet in the workbook's order, shared and inline strings, numbers, booleans,
the value a formula last came to, and dates told from numbers by their cell's
number format — which is the only thing in the file that says 46000 is the
sixth of December. Charts, styles beyond the number format, and formulas
themselves are not read.

A workbook is a zip, and a zip says how large its parts are before anybody
unpacks them, which an attacker can lie about. Every part is read through a
limit, and the workbook as a whole has one.
*/
package xlsx
