package methods

import "fmt"

//example variable declaration
func VariableDeclaration() {
	//deklarasi variabel menggunakan keyword var
	var firstName string = "hiskia"
	var lastName string

	lastName = "parhusip"

	//Penggunaan fungsi fmt
	fmt.Printf("hello hiskia parhusip!\n") //Printf tidak menghasilkan baris baru
	fmt.Printf("hello %s %s!\n", firstName, lastName)
	fmt.Println("hello", firstName, lastName+"!") //Println menghasilkan baris baru
}

//deklarasi variabel tanpa tipe data
func VariableDeclaration2() {
	var firstName string = "hiskia"
	lastName := "parhusip" //contah tanpa tipe data menggunakan ':='
	lastName = "hiskia"
	lastName = "andar" // tanda ':=' hanya digunakan sekali di awal saat deklarasi untuk assignment selanjutnya menggunakan '='

	fmt.Printf("hello %s %s!\n", firstName, lastName)
}

//deklarasi multi variabel
func VariableDeclaration3() string {

	//cara 1
	var first, second, third string
	first, second, third = "satu", "dua", "tiga"

	//cara 2
	var fourth, fifth, sixth string = "empat", "limat", "enam"

	//cara 3 --kalau ingin lebih ringkas
	seventh, egiht, ninth := "tujuh", "delapan", "sembilan"

	//cara 4 --deklarasi dengan variabel yang berbeda tipe data
	one, isFriday, twoPointTwo, say := 1, true, 2.2, "hello"

	fmt.Printf(first, second, third, fourth, fifth, sixth, seventh, egiht, ninth, one, isFriday, twoPointTwo, say)

	return first

}

/* contoh variabel underscore '_'
Go memiliki aturan unik yaitu tidak boleh ada satupun variable yang menganggur, artinya semua variable yang di deklarasikan harus digunakan. Jika tidak diguanakan akan error.
Underscore ( _ ) adalah reserved variabel yang bisa dimanfaatkan untuk menampung nilai yang tidak dipakai.
*/
func VariableDeclaration4() {
	_ = "belajar golang" // variabel '_' adalah predefined, jadi tidak perlu menggunakan ':='
	_ = "test 123"
	name, _ := "hiskia", "parhusip" // value hiskia akan di tampung di name sedangkan value parhusip akan ditampung di variabel underscore, menandakan nilai tersebut tidak akan digunakan

	fmt.Println(name)
	/* perlu di ketahui bahwa isi variabel '_' tidak dapat ditampilkan (data yang sudah masuk varibel tersebut akan hilang*/
}

//deklarasi variabel menggunakan keyword new
func VariableDeclaration5() {
	//fungsi new digunakan untuk membuat variabel pointer dengan tipe data tertentu. Nilai data defaultnya akan menyesuaikan tipe datanya
	name := new(string)

	fmt.Println(name)  //akan tampil berupa hexadecimal, untuk menampilkan nilai asilinya, variable perlu di-dereference terlebih dahulu, dengan cara menggunakan asterisk (*) sebelum nama variabel
	fmt.Println(*name) //akan tampil empty string "", (*) dipakai untuk menampilkan nilai aslinya
}

//deklarasi variable menggunakan variabel make
func VariableDeclaration6() {
	/* fungsi make() hanya bisa digunakan untuk pembuatan beberapa jenis variabel saja, yaitu:
	- channel
	- slice
	-map
	*/
}

func CallVariableDeclaration() {
	VariableDeclaration()
	VariableDeclaration2()
	_ = VariableDeclaration3()
	VariableDeclaration4()
	VariableDeclaration5()
}
