package socketserver

import (
	"log"
	"os"
	"testing"

	"github.com/joho/godotenv"
)

func TestMain(m *testing.M) {
	if err := godotenv.Overload("../.env.test"); err != nil {
		log.Fatal(err)
	}
	os.Exit(m.Run())
}
