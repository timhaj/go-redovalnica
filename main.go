package main

import (
	"fmt"
	"log"
	"os"
	"strconv"

	"github.com/urfave/cli/v3"
	"github.com/username/go-redovalnica/redovalnica"
)

func main() {
	app := &cli.App{
		Name:  "redovalnica",
		Usage: "Aplikacija za vodenje ocen študentov",
		Flags: []cli.Flag{
			&cli.IntFlag{
				Name:  "stOcen",
				Value: 6,
				Usage: "Najmanjše število ocen za povprečno oceno",
			},
			&cli.IntFlag{
				Name:  "minOcena",
				Value: 0,
				Usage: "Najmanjša možna ocena",
			},
			&cli.IntFlag{
				Name:  "maxOcena",
				Value: 10,
				Usage: "Največja možna ocena",
			},
		},
		Action: func(c *cli.Context) error {
			stOcen := c.Int("stOcen")
			minOcena := c.Int("minOcena")
			maxOcena := c.Int("maxOcena")

			studenti := make(map[string]redovalnica.Student)

			// dodamo nekaj študentov
			studenti["63230099"] = redovalnica.Student{"T", "H", []int{10, 9, 8}}
			studenti["63230244"] = redovalnica.Student{"Ž", "P", []int{6, 7, 5, 8}}
			studenti["63230003"] = redovalnica.Student{"J", "R", []int{4, 5, 3, 5}}

			redovalnica.IzpisVsehOcen(studenti)

			// dodajanje ocen
			redovalnica.DodajOceno(studenti, "63230099", 10, minOcena, maxOcena)
			redovalnica.DodajOceno(studenti, "63230244", 11, minOcena, maxOcena) // neveljavna
			redovalnica.DodajOceno(studenti, "63421631622412421154", 7, minOcena, maxOcena) // neobstaja

			redovalnica.DodajOceno(studenti, "63230099", 9, minOcena, maxOcena)
			redovalnica.DodajOceno(studenti, "63230099", 10, minOcena, maxOcena)
			redovalnica.DodajOceno(studenti, "63230099", 8, minOcena, maxOcena)
			redovalnica.DodajOceno(studenti, "63230099", 9, minOcena, maxOcena)

			redovalnica.DodajOceno(studenti, "63230244", 6, minOcena, maxOcena)
			redovalnica.DodajOceno(studenti, "63230244", 6, minOcena, maxOcena)

			fmt.Println()
			redovalnica.IzpisVsehOcen(studenti)

			redovalnica.IzpisiKoncniUspeh(studenti, stOcen)

			return nil
		},
	}

	err := app.Run(os.Args)
	if err != nil {
		log.Fatal(err)
	}
}