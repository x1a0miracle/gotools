// rename: 批量替换文件名中指定字符串的小工具
//
// 用法示例:
//
//	rename -dir ./files -from "old" -to "new"          # 替换当前目录下所有文件名中的 old 为 new
//	rename -from " " -to "_" -r                        # 递归处理, 空格替换为下划线
//	rename -from "(1)" -to "" -dry                     # 试运行: 只打印不执行
//	rename -from "a" -to "b" -workers 8 -interval 100ms
package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

type job struct {
	dir  string
	name string // 旧文件名
	new  string // 新文件名
}

func main() {
	var (
		dir       = flag.String("dir", ".", "目标目录")
		from      = flag.String("from", "", "要被替换的字符串 (必填)")
		to        = flag.String("to", "", "替换为的字符串 (可为空)")
		recursive = flag.Bool("r", false, "递归处理子目录")
		dryRun    = flag.Bool("dry", false, "试运行: 只打印将要执行的操作, 不实际修改")
		interval  = flag.Duration("interval", 0, "每次重命名之间的间隔时间, 如 100ms、1s")
		workers   = flag.Int("workers", 1, "并行任务数")
	)
	flag.Parse()

	if *from == "" {
		fmt.Fprintln(os.Stderr, "错误: -from 不能为空")
		flag.Usage()
		os.Exit(2)
	}
	if *workers < 1 {
		*workers = 1
	}

	// 收集需要重命名的文件
	var jobs []job
	err := filepath.WalkDir(*dir, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			if path != *dir && !*recursive {
				return filepath.SkipDir
			}
			return nil
		}
		name := d.Name()
		if !strings.Contains(name, *from) {
			return nil
		}
		jobs = append(jobs, job{
			dir:  filepath.Dir(path),
			name: name,
			new:  strings.ReplaceAll(name, *from, *to),
		})
		return nil
	})
	if err != nil {
		fmt.Fprintf(os.Stderr, "遍历目录失败: %v\n", err)
		os.Exit(1)
	}

	if len(jobs) == 0 {
		fmt.Println("没有需要重命名的文件")
		return
	}

	fmt.Printf("共找到 %d 个待处理文件 (workers=%d, interval=%s, dry=%v)\n",
		len(jobs), *workers, *interval, *dryRun)

	// 全局限速器: 控制所有 worker 的整体节奏
	var ticker *time.Ticker
	var tick <-chan time.Time
	if *interval > 0 {
		ticker = time.NewTicker(*interval)
		tick = ticker.C
		defer ticker.Stop()
	}

	jobCh := make(chan job)
	var wg sync.WaitGroup
	var done, failed int64

	for i := 0; i < *workers; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			for j := range jobCh {
				if tick != nil {
					<-tick
				}
				oldPath := filepath.Join(j.dir, j.name)
				newPath := filepath.Join(j.dir, j.new)

				if *dryRun {
					fmt.Printf("[试运行] %s -> %s\n", oldPath, newPath)
					atomic.AddInt64(&done, 1)
					continue
				}
				if _, err := os.Stat(newPath); err == nil {
					fmt.Printf("[跳过] 目标已存在: %s\n", newPath)
					atomic.AddInt64(&failed, 1)
					continue
				}
				if err := os.Rename(oldPath, newPath); err != nil {
					fmt.Printf("[失败] %s: %v\n", oldPath, err)
					atomic.AddInt64(&failed, 1)
					continue
				}
				fmt.Printf("[完成] %s -> %s\n", oldPath, newPath)
				atomic.AddInt64(&done, 1)
			}
		}(i)
	}

	for _, j := range jobs {
		jobCh <- j
	}
	close(jobCh)
	wg.Wait()

	fmt.Printf("结束: 成功 %d, 失败/跳过 %d\n", done, failed)
}
