package redovalnica

import "fmt"

type Student struct {
	Ime string
	Priimek string
	Ocene []int
}

// Funckija "DodajOceno" doda oceno študentu z vpisno številko podano kot argument, hkrati pa preverja da je ta ocena v pravilnih mejah
func DodajOceno(studenti map[string]Student, vpisnaStevilka string, ocena int, minOcena, maxOcena int) {
	if ocena < minOcena || ocena > maxOcena {
		fmt.Printf("Ocena %d ni veljavna (ocena mora biti med %d in %d).\n", ocena, minOcena, maxOcena)
		return
	}

	st, obstaja := studenti[vpisnaStevilka]
	if !obstaja {
		fmt.Printf("Študenta z vpisno številko %s ni na seznamu.\n", vpisnaStevilka)
		return
	}

	st.Ocene = append(st.Ocene, ocena)
	studenti[vpisnaStevilka] = st
}

// Funkcija "IzpisVsehOcen" izpiše podatke o vseh študentu ter o njihovih ocenah
func IzpisVsehOcen(studenti map[string]Student) {
	fmt.Println("Redovalnica:")
	for k, st := range studenti {
		fmt.Printf("%s - %s %s: %v\n", k, st.Ime, st.Priimek, st.Ocene)
	}
	fmt.Println()
}

// Funkcija "IzpisiKoncniUspeh" izpiše končni uspeh vseh študentov, ki imajo vsaj toliko ocen, kot znaša parameter "stOcen"
func IzpisiKoncniUspeh(studenti map[string]Student, stOcen int) {
	for k, st := range studenti {
		p := povprecje(studenti, k, stOcen)
		fmt.Printf("%s %s: povprečna ocena %.1f -> ", st.Ime, st.Priimek, p)
		if p >= 9.0 {
			fmt.Println("Odličen študent!")
		} else if p >= 6.0 {
			fmt.Println("Povprečen študent")
		} else {
			fmt.Println("Neuspešen študent")
		}
	}
	fmt.Println()
}

// Funkcija "povprecje" vrne povprečje ocen študenta z vpisno številko, podano kot argument
func povprecje(studenti map[string]Student, vpisnaStevilka string, stOcen int) float64 {
	st, obstaja := studenti[vpisnaStevilka]
	if !obstaja {
		return -1.0
	}

	n := len(st.Ocene)
	if n < stOcen {
		return 0.0
	}

	sum := 0
	for _, o := range st.Ocene {
		sum += o
	}
	return float64(sum) / float64(n)
}