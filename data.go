package main

type Destinasi struct {
	Nama           string
	Kota           string
	HargaRibu      int
	Rating         float64
	KapasitasMaks  int
	BiayaRombongan int
}

var datasetAsli = []Destinasi{
	{"Gunung Tangkuban Perahu", "Bandung", 30, 4.5, 34, 0},
	{"Jalan Braga", "Bandung", 0, 4.7, 23, 0},
	{"Gedung Sate", "Bandung", 5, 4.6, 55, 0},
	{"Trans Studio Bandung", "Bandung", 280, 4.5, 51, 0},
	{"Taman Hutan Raya Ir. H. Djuanda", "Bandung", 15, 4.5, 48, 0},
	{"Farm House Susu Lembang", "Bandung", 30, 4.4, 37, 0},
	{"Kebun Binatang Bandung", "Bandung", 20, 4.0, 33, 0},
	{"Kawah Putih", "Bandung", 81, 4.5, 89, 0},
	{"Tebing Karaton", "Bandung", 15, 4.5, 31, 0},
	{"Dusun Bambu", "Bandung", 25, 4.5, 95, 0},
	{"Museum Geologi Bandung", "Bandung", 2, 4.6, 74, 0},
	{"Museum Konferensi Asia Afrika", "Bandung", 0, 4.6, 24, 0},
	{"Masjid Raya Bandung", "Bandung", 0, 4.7, 23, 0},
	{"Dago Dreampark", "Bandung", 40, 4.2, 31, 0},
	{"Orchid Forest Cikole", "Bandung", 50, 4.6, 47, 0},
	{"Taman Pintar Yogyakarta", "Yogyakarta", 6, 4.5, 49, 0},
	{"Keraton Yogyakarta", "Yogyakarta", 15, 4.6, 84, 0},
	{"Sindu Kusuma Edupark (SKE)", "Yogyakarta", 20, 4.2, 97, 0},
	{"Museum Benteng Vredeburg", "Yogyakarta", 3, 4.6, 23, 0},
	{"De Mata Museum Jogja", "Yogyakarta", 50, 4.4, 91, 0},
	{"Kampung Wisata Taman Sari", "Yogyakarta", 5, 4.6, 45, 0},
	{"Situs Warungboto", "Yogyakarta", 0, 4.4, 89, 0},
	{"Nol Kilometer Jl. Malioboro", "Yogyakarta", 0, 4.7, 73, 0},
	{"Gembira Loka Zoo", "Yogyakarta", 60, 4.5, 48, 0},
	{"Sumur Gumuling", "Yogyakarta", 7, 4.5, 77, 0},
}

func ambilDataUji(kota string, jumlahRombongan int, inputSize int, budgetRibu int, skenario int) []Destinasi {
	var kandidat []Destinasi
	for i := 0; i < len(datasetAsli); i++ {
		if datasetAsli[i].Kota == kota && datasetAsli[i].KapasitasMaks >= jumlahRombongan {
			kandidat = append(kandidat, datasetAsli[i])
		}
	}

	if len(kandidat) == 0 || inputSize <= 0 {
		return []Destinasi{}
	}

	var hasil []Destinasi
	for i := 0; i < inputSize; i++ {
		item := kandidat[i%len(kandidat)]
		biaya := item.HargaRibu * jumlahRombongan

		if skenario == 2 {
			biaya = budgetRibu + 100
		} else if skenario == 3 {
			biaya = 1
		}

		item.BiayaRombongan = biaya
		hasil = append(hasil, item)
	}
	return hasil
}
