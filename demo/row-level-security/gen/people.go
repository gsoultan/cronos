// Copyright (c) 2026 Gembit Soultan Shirazi <gembit.soultan@gmail.com>
// SPDX-License-Identifier: BUSL-1.1
//
// The people in the sample's seats, and the expense claims they file.

package main

import "fmt"

// named are the seats the sample's viewers sit in, so that "Dewi sees her
// team" is about a Dewi who is on the chart. Everybody else is generated.
var named = map[string]string{
	"P-CEO":           "Gita Prameswari",
	"P-RET":           "Budi Santoso",
	"P-RET-JKT":       "Dewi Lestari",
	"P-RET-JKT-SALES": "Ana Wijaya",
	"P-LOG-SGP-WH":    "Eko Prasetyo",
}

var (
	firsts = []string{"Adi", "Bayu", "Clara", "Dimas", "Elena", "Farah", "Galih", "Hana",
		"Irfan", "Joko", "Kartika", "Lina", "Made", "Nadia", "Omar", "Putri", "Rizky",
		"Sari", "Tono", "Umar", "Vina", "Wulan", "Yusuf", "Zahra", "Mei Ling", "Wei Jie",
		"Priya", "Arjun", "Siti", "Hendra"}
	lasts = []string{"Halim", "Gunawan", "Tan", "Lim", "Kusuma", "Hartono", "Nugroho",
		"Rahman", "Wibowo", "Ng", "Saputra", "Chandra", "Setiawan", "Kurniawan", "Lee",
		"Hidayat", "Suryadi"}
)

// mix is splitmix64: a hash of a few integers, so the data is repeatable
// without a random source.
func mix(xs ...int) int {
	z := uint64(0x9E3779B97F4A7C15)
	for _, x := range xs {
		z += uint64(x) * 0xBF58476D1CE4E5B9
		z = (z ^ (z >> 30)) * 0xBF58476D1CE4E5B9
		z = (z ^ (z >> 27)) * 0x94D049BB133111EB
		z ^= z >> 31
	}
	return int(z >> 1)
}

// pay is a month's salary by level, before each person's own spread.
var pay = map[int]float64{1: 24000, 2: 16500, 3: 9800, 4: 6400, 5: 3900}

// employees seats one person in each position.
func employees(ps []position) [][]any {
	used := map[string]bool{}
	for _, n := range named {
		used[n] = true
	}
	rows := make([][]any, 0, len(ps))
	for i, p := range ps {
		name, ok := named[p.id]
		for k := 0; !ok; k++ {
			h := mix(i, k)
			name = firsts[h%len(firsts)] + " " + lasts[(h/97)%len(lasts)]
			ok = !used[name]
		}
		used[name] = true
		h := mix(i, 77)
		hired := fmt.Sprintf("%d-%02d-%02d", 2014+h%12, 1+(h/13)%12, 1+(h/7)%28)
		salary := pay[p.level] * (0.9 + float64(h%21)/100)
		rows = append(rows, []any{fmt.Sprintf("E-%03d", i+1), name, p.id,
			p.loc, p.org, p.dept, hired, float64(int(salary))})
	}
	return rows
}

var categories = []struct {
	name string
	base float64
}{{"Travel", 420}, {"Meals", 65}, {"Supplies", 140}, {"Training", 380}}

// claims files roughly seven claims in ten months for each employee, for
// January to October 2026. September and October are still being approved.
func claims(staff [][]any) [][]any {
	var rows [][]any
	for i, e := range staff {
		for m := 1; m <= 10; m++ {
			h := mix(i, m, 3)
			if h%10 >= 7 {
				continue
			}
			c := categories[(h/10)%len(categories)]
			amount := c.base * (0.5 + float64((h/40)%100)/100)
			status := "Approved"
			switch {
			case m >= 9 && h%3 == 0:
				status = "Pending"
			case h%17 == 0:
				status = "Rejected"
			}
			rows = append(rows, []any{fmt.Sprintf("X-%05d", len(rows)+1), e[0],
				fmt.Sprintf("2026-%02d-%02d", m, 1+(h/5)%27), c.name,
				float64(int(amount*100)) / 100, status})
		}
	}
	return rows
}
