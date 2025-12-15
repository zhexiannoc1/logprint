package logprint

import (
	"fmt"
	"time"
)

func Error(err error) {
	t := time.Now()
	fmt.Printf("[error]: %s: %s\n", t.Format("2006-01-02 13:14:15.000"), err.Error())
}
