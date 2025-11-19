package main

import (
	"fmt"
	"log"
	"os"
	"context"

	"github.com/urfave/cli/v3"
	"github.com/timhaj/go-redovalnica/redovalnica"
)

func main() {
	app := &cli.Command{
		Name:  "redovalnica",
		Usage: "Redovalnica za ocene študentov",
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
		Action: func(ctx context.Context, cmd *cli.Command) error {
			stOcen := cmd.Int("stOcen")
			minOcena := cmd.Int("minOcena")
			maxOcena := cmd.Int("maxOcena")

			studenti := make(map[string]redovalnica.Student)

			studenti["63230099"] = redovalnica.Student{"Tim", "Hajdinjak", []int{10, 9, 8}}
			studenti["63230244"] = redovalnica.Student{"Žan", "Petkovšek", []int{6, 7, 5, 8}}
			studenti["63230003"] = redovalnica.Student{"Jernej", "Rigler", []int{4, 5, 3, 5}}

			redovalnica.IzpisVsehOcen(studenti)

			redovalnica.DodajOceno(studenti, "63230099", 10, minOcena, maxOcena)
			redovalnica.DodajOceno(studenti, "63230244", 11, minOcena, maxOcena)
			redovalnica.DodajOceno(studenti, "63421631622412421154", 7, minOcena, maxOcena)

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

	if err := app.Run(context.Background(), os.Args); err != nil {
		log.Fatal(err)
	}
}