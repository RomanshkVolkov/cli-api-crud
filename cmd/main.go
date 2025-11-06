package main

import (
	"api-crud-generator/internal/generator"
	"flag"
	"fmt"
	"log"
)

//TIP <p>To run your code, right-click the code and select <b>Run</b>.</p> <p>Alternatively, click
// the <icon src="AllIcons.Actions.Execute"/> icon in the gutter and select the <b>Run</b> menu item from here.</p>

func main() {
	var (
		projectName        = flag.String("pn", "", "project name")
		singularEntityName = flag.String("se", "", "singular entity name")
		pluralEntityName   = flag.String("pe", "", "plural entity name")
	)
	flag.Parse()

	if *singularEntityName == "" {
		log.Fatal("The entity Name \"-se\" is required")
	}

	if *pluralEntityName == "" {
		log.Fatal("The entity Name \"-pe\" is required")
	}

	if *projectName == "" {
		log.Fatal("The project Name \"-pn\" is required")
	}

	err := generator.GenerateCrud(*singularEntityName, *pluralEntityName, *projectName)
	if err != nil {
		log.Fatal("Error generando archivo: ", err)
	}

	fmt.Printf("Se ha creado el crud correctamente en el projecto %s. \n", *projectName)
}
