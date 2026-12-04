// Command gencontract writes the TypeScript API contract from the Go API
// (internal/contract). Run it from the app folder: `npm run generate`.
package main

import (
	"log"
	"os"

	"github.com/harvey-withington/bruv-2.0/app/internal/contract"
)

func main() {
	out, err := contract.Generate(".", contract.BRUV)
	if err != nil {
		log.Fatal(err)
	}
	if err := os.WriteFile(contract.Output, out, 0o644); err != nil {
		log.Fatal(err)
	}
}
