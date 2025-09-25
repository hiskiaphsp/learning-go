package methods

import "fmt"

/*
Konstanta
digunakan untuk variabel yang nilainya tidak berubah
*/
/* Penggunaan Konstanta */
func constanta1() {
	const firstName string = "hiskia"
	fmt.Print("hello ", firstName, "!\n")

	//tidak perlu menambahkan tipe data
	const lastName = "parhusip"
	fmt.Print("nice to meet you ", lastName, "!\n")

	//penggunakan fungsi fmt.Print(): di contoh di bawah ini akan menampilkan ouput yang sama dengan cara yang berbeda beda
	fmt.Println("hiskia parhusip")
	fmt.Println("hiskia", "parhusip")

	fmt.Print("hiskia parhusip\n")
	fmt.Print("hiskia ", "parhusip\n")
	fmt.Print("hiskia", " ", "parhusip\n")
}

/* Multi constanta */
func constanta2() {

	const (
		square         = "kotak" //di deklarasikan dengan type inference
		isToday  bool  = true    //di deklarasikan dengan manifest typing
		numeric  uint8 = 1       //di deklarasikan dengan manifest typing
		floatNum       = 2.2     //di deklarasikan dengan type inference
	)

	const (
		a = "konstanta"
		b // bernilai sama dengan a
	)

	const (
		today    string = "senin"
		sekarang        //bernilai senin
		isToday2 = true
	)

	const satu, dua = 1, 2                     // di deklarasikan menggunakan pakai type inference
	const three, four string = "tiga", "empat" //di deklariskan pakai manifest typing

}

func CallConstanta() {
	constanta1()
}
