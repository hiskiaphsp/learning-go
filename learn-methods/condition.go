package methods

import "fmt"

/* Seleksi kondisi menggunakan keyword if, else if, & else */
func condition1() {
	var point = 8

	if point == 10 {
		fmt.Println("lulus dengan nilai sempurna")
	} else if point > 5 {
		fmt.Println("lulus")
	} else if point == 4 {
		fmt.Println("hampir lulus")
	} else {
		fmt.Printf("tidak lulus. nilai anda %d\n", point)
	}
}

/* Variabel temporary pada if - else */
func condition2() {
	var point = 8840.0
	// variabel percent hanya bisa di panggil di dalam if - else
	if percent := point / 100; percent >= 100 {
		fmt.Printf("%.1f%s perfect!\n", percent, "%")
	} else if percent >= 70 {
		fmt.Printf("%.1f%s good\n", percent, "%")
	} else {
		fmt.Printf("%.1f%s not bad\n", percent, "%")
	}
}

/* Kondisi menggunakan switch - case */

func condition3() {
	var point = 6

	switch point {
	case 8:
		fmt.Println("perfect")
	case 7:
		fmt.Println("awesome")
	default:
		fmt.Println("not bad")
	}
}

/* switch - case pada banyak kondisi */
func condition4() {
	var point = 6

	switch point {
	case 8:
		fmt.Println("perfect")
	case 7, 6, 5, 4:
		fmt.Println("awesome")
	default:
		fmt.Println("not bad")
	}
}

/* Kurung kurawal pada 'case' & 'default' */
func condition5() {
	var point = 6

	switch point {
	case 8:
		fmt.Println("perfect")
	case 7, 6, 5, 4:
		fmt.Println("awesome")
	default:
		{
			//tanda '{}' bagus digunakan jika state lebih dari 1, sehingga membuat code lebih rapih
			fmt.Println("not bad")
			fmt.Println("you can be better!")
		}
	}
}

/* switch dengan gaya if - else */

func condition6() {
	var point = 6
	//variabel point tidak diletakkan setelah switch (di pakai lansung di case nya)
	switch {
	case point == 8:
		fmt.Println("perfect")
	case (point < 8) && (point > 3):
		fmt.Println("awesome")
	default:
		{
			fmt.Println("not bad")
			fmt.Println("you need to learn more")
		}
	}
}

/* Keyword fallthrough Dalam switch */
func condition7() {
	var point = 2

	switch {
	case point == 8:
		fmt.Println("perfect")
	case (point < 8) && (point > 3):
		fmt.Println("awesome")
		fallthrough // digunakan untuk melanjutkan pengecekan ke kondisi selanjutnya, tapi akan bernilai true di kondisi selanjutnya
	case point < 5:
		fmt.Println("you need to learn more")
	default:
		{
			fmt.Println("not bad")
			fmt.Println("you need to learn more")
		}
	}
}

/* Kondisi bersarang (neseted*/
func condition8() {
	var point = 10

	if point > 7 {
		switch point {
		case 10:
			fmt.Println("perfect!")
		default:
			fmt.Println("nice!")
		}
	} else {
		if point == 5 {
			fmt.Println("not bad")
		} else if point == 3 {
			fmt.Println("keep trying")
		} else {
			fmt.Println("you can do it")
			if point == 0 {
				fmt.Println("try harder!")
			}
		}
	}
}

func CallCondition() {
	// condition1()
	// condition2()
	// condition3()
	// condition5()
	// condition6()
	// condition7()
	condition8()
}
