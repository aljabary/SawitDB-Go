package main

import (
	"fmt"

	"github.com/WowoEngine/SawitDB-Go/internal/app"
	"github.com/WowoEngine/SawitDB-Go/internal/engine"
)

func main() {
	db, _ := app.Bootstrap()

	query(db, "LAHAN sawit")

	query(db, "TANAM KE sawit (id, bibit, umur) BIBIT (101, 'Dura', 2)")
	query(db, "TANAM KE sawit (id, bibit, umur) BIBIT (102, 'Tenera', 5)")
	query(db, "TANAM KE sawit (id, bibit, umur) BIBIT (103, 'Pisifera', 1)")
	query(db, "PANEN * DARI sawit DIMANA id='103'")
	query(db, "PUPUK sawit DENGAN bibit='Dura' DIMANA id='103'")
	query(db, "GUSUR DARI sawit DIMANA id='103'")
	query(db, "BAKAR LAHAN sawit")
}

func query(db *engine.SawitDB, q string) {
	res, err := db.Query(q, nil)
	if err != nil {
		fmt.Printf("Query error '%s': %v\n", q, err)
	} else {
		fmt.Printf("Query '%s': %v\n", q, res)
	}
}
