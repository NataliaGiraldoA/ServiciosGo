package records_go

import (
	"eCommerce/db"
	"log"
)

func main() {
	db.Connect()
	log.Println("Aplicación iniciada correctamente")
}
