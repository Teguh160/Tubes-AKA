package main

import (
	"fmt"
	"html/template"
	"net/http"
	"strconv"
	"time"
)

type ChartPoint struct {
	N       int
	X       int
	YIt     int
	YRc     int
	LabelIt string
	LabelRc string
}

type BarisBenchmark struct {
	N        int
	WaktuIt  string
	WaktuRc  string
	TampilIt bool
	TampilRc bool
}

type PageData struct {
	Kota           string
	Rombongan      int
	BudgetRp       int
	BudgetFmt      string
	Skenario       int
	N              int
	Metode         int
	PesanError     string
	TampilIt       bool
	TampilRc       bool
	WaktuItTunggal string
	WaktuRcTunggal string
	JumlahTerpilih int
	TotalRatingFmt string
	TotalBiayaFmt  string
	PaketTerpilih  []Destinasi
	HasilBenchmark []BarisBenchmark
	PointsIt       string
	PointsRc       string
	ChartPoints    []ChartPoint
	MaxYLabel      string
	MidYLabel      string
}

func ambilInt(r *http.Request, key string, defaultVal int) int {
	val, err := strconv.Atoi(r.URL.Query().Get(key))
	if err != nil || val <= 0 {
		return defaultVal
	}
	return val
}

func formatRupiahRibu(ribu int) string {
	if ribu <= 0 {
		return "Gratis"
	}
	angka := ribu * 1000
	s := strconv.Itoa(angka)
	var hasil []byte
	hitung := 0
	for i := len(s) - 1; i >= 0; i-- {
		if hitung > 0 && hitung%3 == 0 {
			hasil = append(hasil, '.')
		}
		hasil = append(hasil, s[i])
		hitung++
	}
	for i, j := 0, len(hasil)-1; i < j; i, j = i+1, j-1 {
		hasil[i], hasil[j] = hasil[j], hasil[i]
	}
	return "Rp " + string(hasil)
}

func main() {
	tmpl := template.Must(template.ParseFiles("index.html"))

	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		kota := q.Get("kota")
		if kota == "" {
			kota = "Bandung"
		}

		metode := ambilInt(r, "metode", 3)
		nInput := ambilInt(r, "n", 16)
		if (metode == 2 || metode == 3) && nInput > 22 {
			nInput = 22
		}

		budgetRp := ambilInt(r, "budget", 2500000)
		budgetRibu := budgetRp / 1000

		data := PageData{
			Kota:           kota,
			Rombongan:      ambilInt(r, "rombongan", 20),
			BudgetRp:       budgetRp,
			BudgetFmt:      formatRupiahRibu(budgetRibu),
			Skenario:       ambilInt(r, "skenario", 1),
			N:              nInput,
			Metode:         metode,
			TampilIt:       metode == 1 || metode == 3,
			TampilRc:       metode == 2 || metode == 3,
			WaktuItTunggal: "-",
			WaktuRcTunggal: "-",
			TotalRatingFmt: "0.00",
			TotalBiayaFmt:  "Rp 0",
		}

		// 1. Jalankan Optimasi pada Input Size Tunggal (n)
		dataUji := ambilDataUji(data.Kota, data.Rombongan, data.N, budgetRibu, data.Skenario)
		if len(dataUji) == 0 {
			data.PesanError = "Tidak ada destinasi yang sanggup menampung jumlah rombongan tersebut."
		} else {
			if data.TampilIt {
				t0 := time.Now()
				hasilIt := knapsackIteratif(dataUji, budgetRibu)
				wIt := float64(time.Since(t0).Nanoseconds()) / 1e6

				data.WaktuItTunggal = fmt.Sprintf("%.4f ms", wIt)
				data.PaketTerpilih = hasilIt
				data.JumlahTerpilih = len(hasilIt)
				data.TotalRatingFmt = fmt.Sprintf("%.2f", totalRating(hasilIt))
				data.TotalBiayaFmt = formatRupiahRibu(totalBiaya(hasilIt))
			}

			if data.TampilRc {
				t0 := time.Now()
				hasilRc := knapsackRekursif(dataUji, budgetRibu)
				wRc := float64(time.Since(t0).Nanoseconds()) / 1e6

				data.WaktuRcTunggal = fmt.Sprintf("%.4f ms", wRc)
				if !data.TampilIt {
					data.PaketTerpilih = hasilRc
					data.JumlahTerpilih = len(hasilRc)
					data.TotalRatingFmt = fmt.Sprintf("%.2f", totalRating(hasilRc))
					data.TotalBiayaFmt = formatRupiahRibu(totalBiaya(hasilRc))
				}
			}
		}

		// 2. Jalankan Benchmark Multi-Input Size (n = 2 s.d. 22) untuk Grafik SVG & Tabel
		if data.PesanError == "" {
			daftarN := []int{2, 5, 8, 10, 12, 15, 18, 20, 22}
			waktuIt := make([]float64, len(daftarN))
			waktuRc := make([]float64, len(daftarN))
			maxWaktu := 0.0

			for i, nVal := range daftarN {
				subUji := ambilDataUji(data.Kota, data.Rombongan, nVal, budgetRibu, data.Skenario)

				if data.TampilIt {
					t0 := time.Now()
					knapsackIteratif(subUji, budgetRibu)
					waktuIt[i] = float64(time.Since(t0).Nanoseconds()) / 1e6
					if waktuIt[i] > maxWaktu {
						maxWaktu = waktuIt[i]
					}
				}

				if data.TampilRc {
					t1 := time.Now()
					knapsackRekursif(subUji, budgetRibu)
					waktuRc[i] = float64(time.Since(t1).Nanoseconds()) / 1e6
					if waktuRc[i] > maxWaktu {
						maxWaktu = waktuRc[i]
					}
				}
			}

			if maxWaktu <= 0 {
				maxWaktu = 1.0
			}

			data.MaxYLabel = fmt.Sprintf("%.2f ms", maxWaktu)
			data.MidYLabel = fmt.Sprintf("%.2f ms", maxWaktu/2.0)

			// Koordinat Kanvas SVG (600 x 230)
			leftPad, plotW := 60, 515
			topPad, plotH := 20, 175

			for i, nVal := range daftarN {
				x := leftPad + (i*plotW)/(len(daftarN)-1)
				yIt := topPad + plotH - int((waktuIt[i]/maxWaktu)*float64(plotH))
				yRc := topPad + plotH - int((waktuRc[i]/maxWaktu)*float64(plotH))

				if data.TampilIt {
					data.PointsIt += fmt.Sprintf("%d,%d ", x, yIt)
				}
				if data.TampilRc {
					data.PointsRc += fmt.Sprintf("%d,%d ", x, yRc)
				}

				data.ChartPoints = append(data.ChartPoints, ChartPoint{
					N:       nVal,
					X:       x,
					YIt:     yIt,
					YRc:     yRc,
					LabelIt: fmt.Sprintf("%.4f", waktuIt[i]),
					LabelRc: fmt.Sprintf("%.4f", waktuRc[i]),
				})

				data.HasilBenchmark = append(data.HasilBenchmark, BarisBenchmark{
					N:        nVal,
					WaktuIt:  fmt.Sprintf("%.4f", waktuIt[i]),
					WaktuRc:  fmt.Sprintf("%.4f", waktuRc[i]),
					TampilIt: data.TampilIt,
					TampilRc: data.TampilRc,
				})
			}
		}

		tmpl.Execute(w, data)
	})

	fmt.Println("Dashboard berjalan di: http://localhost:8080")
	http.ListenAndServe(":8080", nil)
}
