package logprint

import (
	"fmt"
	"time"
)

func Info(msg interface{}) {
	t := time.Now()
	fmt.Printf("[info]: %s: %s\n", t.Format("2006-01-02 13:14:15.000"), msg)
}
