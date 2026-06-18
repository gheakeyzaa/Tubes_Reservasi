package main

import "fmt"

const NMAX int = 100

// ===== STRUCT =====
type Meja struct {
	nomorMeja int
	kapasitas int
	status    string
}

type Pelanggan struct {
	id   int
	nama string
	telp string
}

type Reservasi struct {
	id          int
	idPelanggan int
	nomorMeja   int
	tanggal     string
	waktu       string
	status      string
}

type arrMeja [NMAX]Meja
type arrPelanggan [NMAX]Pelanggan
type arrReservasi [NMAX]Reservasi

// ===== GLOBAL =====
var dataMeja arrMeja
var jumlahMeja int

var dataPelanggan arrPelanggan
var jumlahPelanggan int

var dataReservasi arrReservasi
var jumlahReservasi int

// ===== MEJA =====
func tambahMeja() {
	if jumlahMeja >= NMAX {
		fmt.Println("Data meja penuh!")
		return
	}
	var m Meja
	fmt.Print("Nomor Meja   : ")
	fmt.Scan(&m.nomorMeja)
	fmt.Print("Kapasitas    : ")
	fmt.Scan(&m.kapasitas)
	m.status = "tersedia"
	dataMeja[jumlahMeja] = m
	jumlahMeja++
	fmt.Println("Meja berhasil ditambahkan!")
}

func tampilMeja() {
	if jumlahMeja == 0 {
		fmt.Println("Tidak ada data meja.")
		return
	}
	fmt.Println("No  Nomor Meja  Kapasitas  Status")
	for i := 0; i < jumlahMeja; i++ {
		fmt.Printf("%-4d%-12d%-11d%s\n", i+1, dataMeja[i].nomorMeja, dataMeja[i].kapasitas, dataMeja[i].status)
	}
}

func ubahMeja() {
	var nomor int
	fmt.Print("Nomor meja yang ingin diubah: ")
	fmt.Scan(&nomor)
	for i := 0; i < jumlahMeja; i++ {
		if dataMeja[i].nomorMeja == nomor {
			fmt.Print("Kapasitas baru: ")
			fmt.Scan(&dataMeja[i].kapasitas)
			fmt.Print("Status baru (tersedia/dipesan): ")
			fmt.Scan(&dataMeja[i].status)
			fmt.Println("Data meja berhasil diubah!")
			return
		}
	}
	fmt.Println("Meja tidak ditemukan!")
}

func hapusMeja() {
	var nomor int
	fmt.Print("Nomor meja yang ingin dihapus: ")
	fmt.Scan(&nomor)
	for i := 0; i < jumlahMeja; i++ {
		if dataMeja[i].nomorMeja == nomor {
			for j := i; j < jumlahMeja-1; j++ {
				dataMeja[j] = dataMeja[j+1]
			}
			jumlahMeja--
			fmt.Println("Meja berhasil dihapus!")
			return
		}
	}
	fmt.Println("Meja tidak ditemukan!")
}

// ===== PELANGGAN =====
func tambahPelanggan() {
	if jumlahPelanggan >= NMAX {
		fmt.Println("Data pelanggan penuh!")
		return
	}
	var p Pelanggan
	fmt.Print("ID Pelanggan : ")
	fmt.Scan(&p.id)
	fmt.Print("Nama         : ")
	fmt.Scan(&p.nama)
	fmt.Print("No Telepon   : ")
	fmt.Scan(&p.telp)
	dataPelanggan[jumlahPelanggan] = p
	jumlahPelanggan++
	fmt.Println("Pelanggan berhasil ditambahkan!")
}

func tampilPelanggan() {
	if jumlahPelanggan == 0 {
		fmt.Println("Tidak ada data pelanggan.")
		return
	}
	fmt.Println("ID   Nama            No Telepon")
	for i := 0; i < jumlahPelanggan; i++ {
		fmt.Printf("%-5d%-16s%s\n", dataPelanggan[i].id, dataPelanggan[i].nama, dataPelanggan[i].telp)
	}
}

func ubahPelanggan() {
	var id int
	fmt.Print("ID pelanggan yang ingin diubah: ")
	fmt.Scan(&id)
	for i := 0; i < jumlahPelanggan; i++ {
		if dataPelanggan[i].id == id {
			fmt.Print("Nama baru   : ")
			fmt.Scan(&dataPelanggan[i].nama)
			fmt.Print("Telepon baru: ")
			fmt.Scan(&dataPelanggan[i].telp)
			fmt.Println("Data pelanggan berhasil diubah!")
			return
		}
	}
	fmt.Println("Pelanggan tidak ditemukan!")
}

func hapusPelanggan() {
	var id int
	fmt.Print("ID pelanggan yang ingin dihapus: ")
	fmt.Scan(&id)
	for i := 0; i < jumlahPelanggan; i++ {
		if dataPelanggan[i].id == id {
			for j := i; j < jumlahPelanggan-1; j++ {
				dataPelanggan[j] = dataPelanggan[j+1]
			}
			jumlahPelanggan--
			fmt.Println("Pelanggan berhasil dihapus!")
			return
		}
	}
	fmt.Println("Pelanggan tidak ditemukan!")
}

// ===== RESERVASI =====
func buatReservasi() {
	if jumlahReservasi >= NMAX {
		fmt.Println("Data reservasi penuh!")
		return
	}
	var r Reservasi
	fmt.Print("ID Reservasi : ")
	fmt.Scan(&r.id)
	fmt.Print("ID Pelanggan : ")
	fmt.Scan(&r.idPelanggan)

	// Validasi ID pelanggan
	pelangganAda := false
	for i := 0; i < jumlahPelanggan; i++ {
		if dataPelanggan[i].id == r.idPelanggan {
			pelangganAda = true
			break
		}
	}
	if !pelangganAda {
		fmt.Println("ID pelanggan tidak ditemukan! Daftarkan pelanggan terlebih dahulu.")
		return
	}

	fmt.Print("Nomor Meja   : ")
	fmt.Scan(&r.nomorMeja)

	// Validasi nomor meja
	mejaAda := false
	for i := 0; i < jumlahMeja; i++ {
		if dataMeja[i].nomorMeja == r.nomorMeja {
			mejaAda = true
			if dataMeja[i].status == "dipesan" {
				fmt.Println("Meja sudah dipesan!")
				return
			}
			dataMeja[i].status = "dipesan"
			break
		}
	}
	if !mejaAda {
		fmt.Println("Nomor meja tidak ditemukan! Tambahkan data meja terlebih dahulu.")
		return
	}

	fmt.Print("Tanggal (YYYY-MM-DD): ")
	fmt.Scan(&r.tanggal)
	fmt.Print("Waktu (HH:MM): ")
	fmt.Scan(&r.waktu)
	r.status = "dipesan"

	dataReservasi[jumlahReservasi] = r
	jumlahReservasi++
	fmt.Println("Reservasi berhasil dibuat!")
}

func batalReservasi() {
	var id int
	fmt.Print("ID reservasi yang ingin dibatalkan: ")
	fmt.Scan(&id)
	for i := 0; i < jumlahReservasi; i++ {
		if dataReservasi[i].id == id {
			if dataReservasi[i].status == "dibatalkan" {
				fmt.Println("Reservasi sudah dibatalkan sebelumnya.")
				return
			}

			for j := 0; j < jumlahMeja; j++ {
				if dataMeja[j].nomorMeja == dataReservasi[i].nomorMeja {
					dataMeja[j].status = "tersedia"
					break
				}
			}
			dataReservasi[i].status = "dibatalkan"
			fmt.Println("Reservasi berhasil dibatalkan!")
			return
		}
	}
	fmt.Println("ID reservasi tidak ditemukan!")
}

func tampilReservasi() {
	if jumlahReservasi == 0 {
		fmt.Println("Tidak ada data reservasi.")
		return
	}
	fmt.Println("ID   ID Pelanggan  Meja  Tanggal     Waktu  Status")
	for i := 0; i < jumlahReservasi; i++ {
		fmt.Printf("%-5d%-15d%-6d%-12s%-7s%s\n",
			dataReservasi[i].id,
			dataReservasi[i].idPelanggan,
			dataReservasi[i].nomorMeja,
			dataReservasi[i].tanggal,
			dataReservasi[i].waktu,
			dataReservasi[i].status)
	}
}

// ===== PENCARIAN =====
func sequentialSearchKapasitas() {
	var kap int
	fmt.Print("Cari meja dengan kapasitas: ")
	fmt.Scan(&kap)
	ketemu := false
	for i := 0; i < jumlahMeja; i++ {
		if dataMeja[i].kapasitas == kap {
			fmt.Printf("Ditemukan - Nomor Meja: %d, Kapasitas: %d, Status: %s\n",
				dataMeja[i].nomorMeja, dataMeja[i].kapasitas, dataMeja[i].status)
			ketemu = true
		}
	}
	if !ketemu {
		fmt.Println("Meja dengan kapasitas tersebut tidak ditemukan!")
	}
}

func binarySearchNomor() {
	// Sort dulu berdasarkan nomor meja
	for i := 0; i < jumlahMeja-1; i++ {
		minIdx := i
		for j := i + 1; j < jumlahMeja; j++ {
			if dataMeja[j].nomorMeja < dataMeja[minIdx].nomorMeja {
				minIdx = j
			}
		}
		dataMeja[i], dataMeja[minIdx] = dataMeja[minIdx], dataMeja[i]
	}

	var nomor int
	fmt.Print("Cari nomor meja: ")
	fmt.Scan(&nomor)

	lo, hi := 0, jumlahMeja-1
	for lo <= hi {
		mid := (lo + hi) / 2
		if dataMeja[mid].nomorMeja == nomor {
			fmt.Printf("Ditemukan - Nomor Meja: %d, Kapasitas: %d, Status: %s\n",
				dataMeja[mid].nomorMeja, dataMeja[mid].kapasitas, dataMeja[mid].status)
			return
		} else if dataMeja[mid].nomorMeja < nomor {
			lo = mid + 1
		} else {
			hi = mid - 1
		}
	}
	fmt.Println("Meja tidak ditemukan!")
}

// ===== SORTING =====
func selectionSortMeja() {
	for i := 0; i < jumlahMeja-1; i++ {
		minIdx := i
		for j := i + 1; j < jumlahMeja; j++ {
			if dataMeja[j].kapasitas < dataMeja[minIdx].kapasitas {
				minIdx = j
			}
		}
		dataMeja[i], dataMeja[minIdx] = dataMeja[minIdx], dataMeja[i]
	}
	fmt.Println("Data meja berhasil diurutkan dengan Selection Sort!")
	tampilMeja()
}

func insertionSortMeja() {
	for i := 1; i < jumlahMeja; i++ {
		key := dataMeja[i]
		j := i - 1
		for j >= 0 && dataMeja[j].kapasitas > key.kapasitas {
			dataMeja[j+1] = dataMeja[j]
			j--
		}
		dataMeja[j+1] = key
	}
	fmt.Println("Data meja berhasil diurutkan dengan Insertion Sort!")
	tampilMeja()
}

// ===== STATISTIK =====
func statistik() {
	if jumlahReservasi == 0 {
		fmt.Println("Belum ada data reservasi.")
		return
	}

	// Reservasi per hari
	fmt.Println("=== Reservasi Per Hari ===")
	var tanggal [NMAX]string
	var jumlah [NMAX]int
	jumlahTanggal := 0

	for i := 0; i < jumlahReservasi; i++ {
		ketemu := false
		for j := 0; j < jumlahTanggal; j++ {
			if tanggal[j] == dataReservasi[i].tanggal {
				jumlah[j]++
				ketemu = true
				break
			}
		}
		if !ketemu {
			tanggal[jumlahTanggal] = dataReservasi[i].tanggal
			jumlah[jumlahTanggal] = 1
			jumlahTanggal++
		}
	}

	for i := 0; i < jumlahTanggal; i++ {
		fmt.Printf("Tanggal %s : %d reservasi\n", tanggal[i], jumlah[i])
	}

	// Meja paling sering dipesan
	fmt.Println("=== Meja Paling Sering Dipesan ===")
	var nomorMeja [NMAX]int
	var frekuensi [NMAX]int
	jumlahMejaStats := 0

	for i := 0; i < jumlahReservasi; i++ {
		ketemu := false
		for j := 0; j < jumlahMejaStats; j++ {
			if nomorMeja[j] == dataReservasi[i].nomorMeja {
				frekuensi[j]++
				ketemu = true
				break
			}
		}
		if !ketemu {
			nomorMeja[jumlahMejaStats] = dataReservasi[i].nomorMeja
			frekuensi[jumlahMejaStats] = 1
			jumlahMejaStats++
		}
	}

	maxIdx := 0
	for i := 1; i < jumlahMejaStats; i++ {
		if frekuensi[i] > frekuensi[maxIdx] {
			maxIdx = i
		}
	}
	fmt.Printf("Meja %d paling sering dipesan (%d kali)\n", nomorMeja[maxIdx], frekuensi[maxIdx])
}

// ===== MENU =====
func menuMeja() {
	var pilihan int
	for {
		fmt.Println("\n=== KELOLA DATA MEJA ===")
		fmt.Println("1. Tambah Meja")
		fmt.Println("2. Tampil Meja")
		fmt.Println("3. Ubah Meja")
		fmt.Println("4. Hapus Meja")
		fmt.Println("0. Kembali")
		fmt.Print("Pilihan: ")
		fmt.Scan(&pilihan)
		switch pilihan {
		case 1:
			tambahMeja()
		case 2:
			tampilMeja()
		case 3:
			ubahMeja()
		case 4:
			hapusMeja()
		case 0:
			return
		default:
			fmt.Println("Pilihan tidak valid!")
		}
	}
}

func menuPelanggan() {
	var pilihan int
	for {
		fmt.Println("\n=== KELOLA DATA PELANGGAN ===")
		fmt.Println("1. Tambah Pelanggan")
		fmt.Println("2. Tampil Pelanggan")
		fmt.Println("3. Ubah Pelanggan")
		fmt.Println("4. Hapus Pelanggan")
		fmt.Println("0. Kembali")
		fmt.Print("Pilihan: ")
		fmt.Scan(&pilihan)
		switch pilihan {
		case 1:
			tambahPelanggan()
		case 2:
			tampilPelanggan()
		case 3:
			ubahPelanggan()
		case 4:
			hapusPelanggan()
		case 0:
			return
		default:
			fmt.Println("Pilihan tidak valid!")
		}
	}
}

func menuReservasi() {
	var pilihan int
	for {
		fmt.Println("\n=== RESERVASI MEJA ===")
		fmt.Println("1. Buat Reservasi")
		fmt.Println("2. Tampil Reservasi")
		fmt.Println("3. Batalkan Reservasi")
		fmt.Println("0. Kembali")
		fmt.Print("Pilihan: ")
		fmt.Scan(&pilihan)
		switch pilihan {
		case 1:
			buatReservasi()
		case 2:
			tampilReservasi()
		case 3:
			batalReservasi()
		case 0:
			return
		default:
			fmt.Println("Pilihan tidak valid!")
		}
	}
}

func menuPencarian() {
	var pilihan int
	for {
		fmt.Println("\n=== PENCARIAN ===")
		fmt.Println("1. Cari Berdasarkan Kapasitas (Sequential)")
		fmt.Println("2. Cari Berdasarkan Nomor Meja (Binary)")
		fmt.Println("0. Kembali")
		fmt.Print("Pilihan: ")
		fmt.Scan(&pilihan)
		switch pilihan {
		case 1:
			sequentialSearchKapasitas()
		case 2:
			binarySearchNomor()
		case 0:
			return
		default:
			fmt.Println("Pilihan tidak valid!")
		}
	}
}

func menuSorting() {
	var pilihan int
	for {
		fmt.Println("\n=== PENGURUTAN ===")
		fmt.Println("1. Selection Sort")
		fmt.Println("2. Insertion Sort")
		fmt.Println("0. Kembali")
		fmt.Print("Pilihan: ")
		fmt.Scan(&pilihan)
		switch pilihan {
		case 1:
			selectionSortMeja()
		case 2:
			insertionSortMeja()
		case 0:
			return
		default:
			fmt.Println("Pilihan tidak valid!")
		}
	}
}

func main() {
	var pilihan int
	for {
		fmt.Println("\n============================")
		fmt.Println("   RESERVARESTO - RESTORAN  ")
		fmt.Println("============================")
		fmt.Println("1. Kelola Data Meja")
		fmt.Println("2. Kelola Data Pelanggan")
		fmt.Println("3. Reservasi Meja")
		fmt.Println("4. Pencarian")
		fmt.Println("5. Pengurutan")
		fmt.Println("6. Statistik")
		fmt.Println("0. Keluar")
		fmt.Print("Pilihan: ")
		fmt.Scan(&pilihan)
		switch pilihan {
		case 1:
			menuMeja()
		case 2:
			menuPelanggan()
		case 3:
			menuReservasi()
		case 4:
			menuPencarian()
		case 5:
			menuSorting()
		case 6:
			statistik()
		case 0:
			fmt.Println("Terima kasih telah menggunakan ReservaResto!")
			return
		default:
			fmt.Println("Pilihan tidak valid!")
		}
	}
}