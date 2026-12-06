// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// Reading SQL Server's showplan document into plan nodes and missing indexes.

package explain

import (
	"encoding/xml"
	"strconv"
	"strings"

	"github.com/gsoultan/cronos/internal/core/workload"
)

// xnode is any showplan element. The schema nests an operator's details a
// different depth for every operator, so the document is read whole and
// walked rather than mapped onto structs that would each fit one operator.
type xnode struct {
	XMLName xml.Name
	Attrs   []xml.Attr `xml:",any,attr"`
	Nodes   []xnode    `xml:",any"`
}

func (n xnode) attr(name string) string {
	for _, a := range n.Attrs {
		if a.Name.Local == name {
			return a.Value
		}
	}
	return ""
}

func (n xnode) num(name string) float64 {
	f, _ := strconv.ParseFloat(n.attr(name), 64)
	return f
}

// parseSQLServer takes the outermost RelOp of each statement and every
// MissingIndexGroup, wherever the schema puts them.
func parseSQLServer(raw []byte) ([]workload.Node, []workload.Missing, error) {
	var doc xnode
	if err := xml.Unmarshal(raw, &doc); err != nil {
		return nil, nil, err
	}
	var nodes []workload.Node
	var missing []workload.Missing
	var visit func(n xnode)
	visit = func(n xnode) {
		switch n.XMLName.Local {
		case "RelOp":
			nodes = walkSQLServer(n, 0, nodes)
			return
		case "MissingIndexGroup":
			missing = append(missing, missingOf(n)...)
			return
		}
		for _, c := range n.Nodes {
			visit(c)
		}
	}
	visit(doc)
	return nodes, missing, nil
}

var scans = map[string]bool{"Table Scan": true, "Clustered Index Scan": true, "Index Scan": true}

func walkSQLServer(op xnode, depth int, out []workload.Node) []workload.Node {
	n := workload.Node{Depth: depth, Op: op.attr("PhysicalOp"), Rows: op.num("EstimateRows"),
		Examined: op.num("EstimatedRowsRead"), Cost: op.num("EstimatedTotalSubtreeCost")}
	n.Full = scans[n.Op]
	var conds []string
	var children []xnode
	var own func(x xnode, inPredicate bool)
	own = func(x xnode, inPredicate bool) {
		for _, c := range x.Nodes {
			switch name := c.XMLName.Local; {
			case name == "RelOp":
				children = append(children, c)
			case name == "Object" && n.Table == "":
				n.Table, n.Index = unbracket(c.attr("Table")), unbracket(c.attr("Index"))
			case name == "ScalarOperator" && inPredicate:
				conds = append(conds, strings.NewReplacer("[", "", "]", "").Replace(c.attr("ScalarString")))
			case name == "OutputList" || name == "DefinedValues":
			default:
				own(c, inPredicate || name == "Predicate" || name == "SeekPredicates" || name == "SeekKeys")
			}
		}
	}
	own(op, false)
	n.Condition = strings.Join(conds, " and ")
	out = append(out, n)
	for _, c := range children {
		out = walkSQLServer(c, depth+1, out)
	}
	return out
}

func missingOf(g xnode) []workload.Missing {
	impact, _ := strconv.ParseFloat(g.attr("Impact"), 64)
	var out []workload.Missing
	for _, ix := range g.Nodes {
		if ix.XMLName.Local != "MissingIndex" {
			continue
		}
		m := workload.Missing{Table: unbracket(ix.attr("Table")), Impact: impact}
		for _, grp := range ix.Nodes {
			for _, c := range grp.Nodes {
				col := unbracket(c.attr("Name"))
				switch grp.attr("Usage") {
				case "EQUALITY":
					m.Equality = append(m.Equality, col)
				case "INEQUALITY":
					m.Inequality = append(m.Inequality, col)
				case "INCLUDE":
					m.Include = append(m.Include, col)
				}
			}
		}
		out = append(out, m)
	}
	return out
}
