package logprint // 最好是小写字母，并且最好不要带下划线，要见名知义，看到这个包就知道他是什么功能
import (
	"fmt"
	"time"
)

func Debug(msg interface{}) { // 这里使用Debug是需要使用大写字母开头，因为他需要主函数main.go中调用Debug函数
	t := time.Now()
	fmt.Printf("[debug]: %s: %s\n", t.Format("2006-01-02 13:14:15.000"), msg)
}
