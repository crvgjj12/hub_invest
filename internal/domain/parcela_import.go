package domain

import (
	"regexp"
	"strconv"
)

var reParcelaDesc = regexp.MustCompile(`(\d{1,2})\s*/\s*(\d{1,2})`)

// DetectarParcela reconhece indicador de parcela (ex.: "03/10", "3/12", "PARC 2/6")
// na descrição normalizada de um lançamento importado.
//
// Ignora datas como "12/05" (atual > total) ou "05/03/2026" (seguida de "/").
func DetectarParcela(desc string) (atual, total int, ok bool) {
	matches := reParcelaDesc.FindAllStringSubmatchIndex(desc, -1)
	for _, m := range matches {
		g1Start, g1End := m[2], m[3]
		g2Start, g2End := m[4], m[5]

		if g1Start > 0 {
			prev := desc[g1Start-1]
			if (prev >= '0' && prev <= '9') || prev == '/' {
				continue
			}
		}
		if g2End < len(desc) {
			next := desc[g2End]
			if (next >= '0' && next <= '9') || next == '/' {
				continue
			}
		}

		a, err1 := strconv.Atoi(desc[g1Start:g1End])
		t, err2 := strconv.Atoi(desc[g2Start:g2End])
		if err1 != nil || err2 != nil {
			continue
		}
		if a < 1 || t < 2 || t > 99 || a > t {
			continue
		}
		return a, t, true
	}
	return 0, 0, false
}
