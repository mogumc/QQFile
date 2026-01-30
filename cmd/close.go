package cmd

import "log"

func Close() {
	log.Println("Triggering Gin server close...")
	if ginCancel != nil {
		ginCancel()
	}
}
