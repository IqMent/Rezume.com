package utils

import (
	"log"
)

func LogErrorWithError(funcName, details string, err error) error {
	if err != nil {
		log.Printf("Error in %s: %s - %v", funcName, details, err)
		return err
	}
	return nil
}
