package image

import (
	"fmt"
	"math/rand/v2"
	"time"
)

func newS3Key() string {
	t := time.Now()

	key := fmt.Sprintf("%d/%d/%d", t.Year(), int(t.Month()), rand.Int())

	return key
}
