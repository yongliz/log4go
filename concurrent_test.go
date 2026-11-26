package log4go

import (
	"io"
	"sync"
	"testing"
)

// TestConcurrentWritersRace 验证多个 writer（console+file）并发写日志时，
// 共享的 LogRecord 不再发生数据竞争。用 go test -race 运行即可发现未修复前的竞争：
// intLogf 只创建一份 *LogRecord 分发给所有 filter，而 FormatLogRecord 的 %C 分支
// 会原地修改 rec.Category，多个 writer goroutine 并发读取该字段造成竞争。
func TestConcurrentWritersRace(t *testing.T) {
	format := "[%D %T] [%C] [%L] (%S) %M"

	lg := make(Logger)
	lg.AddFilter("console", FINE, NewFormatLogWriter(io.Discard, format))
	lg.AddFilter("file", FINE, NewFormatLogWriter(io.Discard, format))
	defer lg.Close()

	var wg sync.WaitGroup
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			for j := 0; j < 200; j++ {
				lg.Info("goroutine %d message %d", id, j)
			}
		}(i)
	}
	wg.Wait()
}
