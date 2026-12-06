//go:build !linux

package usblp

import (
	"os"
	"time"
)

// drenar no hace nada fuera de Linux (el POS corre en Linux Mint).
func drenar(*os.File, time.Time) error { return nil }
