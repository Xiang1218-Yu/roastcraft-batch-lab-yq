package ids

import (
	"fmt"
	"sync/atomic"
	"time"
)

var sequence uint64

func New(prefix string) string {
	value := atomic.AddUint64(&sequence, 1)
	return fmt.Sprintf("%s-%s-%04d", prefix, time.Now().UTC().Format("060102150405"), value%10000)
}

func Short(value string) string {
	if len(value) <= 12 {
		return value
	}
	return value[len(value)-12:]
}

func Batch() string {
	return New("batch")
}

func Event() string {
	return New("evt")
}

func Version() string {
	return New("profile")
}

func Notification() string {
	return New("notice")
}
