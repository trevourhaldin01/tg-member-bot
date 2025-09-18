package utils

import (
	"log"
	"time"
)

func Retry(attempts int, delay time.Duration, fn func() error) error {
	var err error
	for i := 1; i <= attempts; i++ {
		err = fn()
		if err == nil {
			return nil
		}
		log.Printf("Retry %d/%d failed: %v", i, attempts, err)
		time.Sleep(delay)
	}
	return err
}
