package main

func knapsackIteratif(data []Destinasi, budgetRibu int) []Destinasi {
	n := len(data)
	if n == 0 || budgetRibu < 0 {
		return []Destinasi{}
	}

	dp := make([][]float64, n+1)
	for i := 0; i <= n; i++ {
		dp[i] = make([]float64, budgetRibu+1)
	}

	for i := 1; i <= n; i++ {
		berat := data[i-1].BiayaRombongan
		nilai := data[i-1].Rating
		for w := 0; w <= budgetRibu; w++ {
			if berat <= w {
				ambil := dp[i-1][w-berat] + nilai
				if ambil > dp[i-1][w] {
					dp[i][w] = ambil
				} else {
					dp[i][w] = dp[i-1][w]
				}
			} else {
				dp[i][w] = dp[i-1][w]
			}
		}
	}

	w := budgetRibu
	var terpilih []Destinasi
	for i := n; i >= 1; i-- {
		if dp[i][w] != dp[i-1][w] {
			terpilih = append(terpilih, data[i-1])
			w -= data[i-1].BiayaRombongan
		}
	}

	for i, j := 0, len(terpilih)-1; i < j; i, j = i+1, j-1 {
		terpilih[i], terpilih[j] = terpilih[j], terpilih[i]
	}
	return terpilih
}

func knapsackRekursif(data []Destinasi, budgetRibu int) []Destinasi {
	n := len(data)
	if n == 0 || budgetRibu < 0 {
		return []Destinasi{}
	}

	var cari func(idx int, sisaBudget int) (float64, []int)
	cari = func(idx int, sisaBudget int) (float64, []int) {
		if idx == n {
			return 0, nil
		}
		if data[idx].BiayaRombongan > sisaBudget {
			return cari(idx+1, sisaBudget)
		}

		nilaiAmbil, idxAmbil := cari(idx+1, sisaBudget-data[idx].BiayaRombongan)
		nilaiAmbil += data[idx].Rating

		nilaiLewat, idxLewat := cari(idx+1, sisaBudget)

		if nilaiAmbil > nilaiLewat {
			gabung := make([]int, 0, len(idxAmbil)+1)
			gabung = append(gabung, idx)
			gabung = append(gabung, idxAmbil...)
			return nilaiAmbil, gabung
		}
		return nilaiLewat, idxLewat
	}

	_, indeksTerpilih := cari(0, budgetRibu)
	var terpilih []Destinasi
	for i := 0; i < len(indeksTerpilih); i++ {
		terpilih = append(terpilih, data[indeksTerpilih[i]])
	}
	return terpilih
}

func totalRating(data []Destinasi) float64 {
	total := 0.0
	for i := 0; i < len(data); i++ {
		total += data[i].Rating
	}
	return total
}

func totalBiaya(data []Destinasi) int {
	total := 0
	for i := 0; i < len(data); i++ {
		total += data[i].BiayaRombongan
	}
	return total
}
