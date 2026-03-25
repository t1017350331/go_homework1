package main

import (
	"context"
	"crypto/md5"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"sync"
	"time"
)

// 无缓冲channel（同步）
func channelDemo() {
	ch := make(chan int)

	go func() {
		ch <- 42 // 发送数据
	}()

	value := <-ch // 接收数据
	fmt.Println(value)
}

// 缓冲channel（异步）
func bufferedChannelDemo() {
	ch := make(chan int, 3) // 缓冲区大小为3

	ch <- 1
	ch <- 2
	ch <- 3
	//ch <- 4 // 这里会阻塞，因为缓冲区满了

	fmt.Println(<-ch) // 1
	fmt.Println(<-ch) // 2
	fmt.Println(<-ch) // 3
}

// channel关闭
func closeChannelDemo() {
	ch := make(chan int, 3)
	ch <- 1
	ch <- 2
	ch <- 3
	close(ch)

	// 关闭后的channel仍然可以读取
	// 不能再发送数据
	for value := range ch {
		fmt.Println(value)
	}
}

func main() {
	hashDemo()
}

// 加密哈希
func hashDemo() {
	data := "Hello World"

	// SHA256
	h := sha256.New()
	h.Write([]byte(data))
	fmt.Printf("SHA256: %x\n", h.Sum(nil))

	// MD5
	m := md5.New()
	m.Write([]byte(data))
	fmt.Printf("MD5: %x\n", m.Sum(nil))
}

// 时间处理
func timeDemo() {
	now := time.Now()
	fmt.Println("当前时间:", now)
	fmt.Println("格式化:", now.Format("2006-01-02 15:04:05"))

	// 解析时间
	t, _ := time.Parse("2006-01-02", "2024-01-01")
	fmt.Println("解析的时间:", t)

	// 计算时间差
	duration := time.Now().Sub(t)
	fmt.Println("时间差:", duration)
}

/*
	type Person struct {
		Name string `json:"name"`
		Age  int    `json:"age"`
	}
*/
func jsonDemo() {
	p := Person{Name: "Alice", Age: 30}

	// 编码
	data, _ := json.Marshal(p)
	fmt.Println(string(data))

	// 解码
	var p2 Person
	err := json.Unmarshal(data, &p2)
	if err != nil {
		return
	}
	fmt.Println(p2)
}

func timeoutContextDemo() {
	fmt.Println("=== 超时Context ===")

	// 设置1秒超时
	ctx, cancel := context.WithTimeout(context.Background(), 1*time.Second)
	defer cancel()

	ch := make(chan string)

	// 模拟一个耗时2秒的操作
	go func() {
		time.Sleep(2 * time.Second)
		ch <- "result"
	}()

	select {
	case result := <-ch:
		fmt.Println("收到结果:", result)
	case <-ctx.Done():
		fmt.Println("操作超时:", ctx.Err()) // 输出: context deadline exceeded
	}
}

func cancellableDemo() {
	fmt.Println("=== 可取消的Context ===")

	ctx, cancel := context.WithCancel(context.Background())

	// 启动工作goroutine
	go func() {
		for {
			select {
			case <-ctx.Done():
				fmt.Println("Goroutine收到取消信号:", ctx.Err())
				return
			default:
				fmt.Println("工作中...")
				time.Sleep(500 * time.Millisecond)
			}
		}
	}()

	// 工作2秒后取消
	time.Sleep(2 * time.Second)
	fmt.Println("发送取消信号")
	cancel()

	// 等待goroutine退出
	time.Sleep(500 * time.Millisecond)
}

func waitGroupDemo1() {
	var wg sync.WaitGroup
	mu := sync.Mutex{}
	sum := 0

	// 启动多个goroutine
	for i := 0; i < 10; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()

			// 执行一些工作
			time.Sleep(100 * time.Millisecond)

			// 更新共享变量
			mu.Lock()
			sum += id
			mu.Unlock()
		}(i)
	}

	wg.Wait() // 等待所有goroutine完成
	fmt.Println("Sum:", sum)
}

/*func producer(ch chan<- int) {
	for i := 0; i < 10; i++ {
		ch <- i
		time.Sleep(100 * time.Millisecond)
	}
	close(ch)
}

func consumer(ch <-chan int, id int) {
	for value := range ch {
		fmt.Printf("Consumer %d received: %d\n", id, value)
		time.Sleep(50 * time.Millisecond)
	}
}*/

func timeoutDemo() {
	ch := make(chan string)

	go func() {
		time.Sleep(2 * time.Second)
		ch <- "result"
	}()

	select {
	case msg := <-ch:
		fmt.Println("收到:", msg)
	case <-time.After(1 * time.Second):
		fmt.Println("超时了")
	}
}

// select语句
func selectDemo() {
	fmt.Println("=== Select示例 ===")

	ch1 := make(chan string)
	ch2 := make(chan string)

	go func() {
		time.Sleep(1 * time.Second)
		ch1 <- "from ch1"
	}()

	go func() {
		time.Sleep(1 * time.Second)
		ch2 <- "from ch2"
	}()

	time.Sleep(1000 * time.Millisecond)

	// 随机选择一个就绪的channel
	select {
	case msg1 := <-ch1:
		fmt.Println(msg1)
	case msg2 := <-ch2:
		fmt.Println(msg2)
	}

}

// 使用WaitGroup
func waitGroupDemo() {
	fmt.Println("=== WaitGroup示例 ===")

	var wg sync.WaitGroup

	for i := 0; i < 5; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			fmt.Printf("Task %d started\n", id)
			time.Sleep(100 * time.Millisecond)
			fmt.Printf("Task %d finished\n", id)
		}(i)
	}

	wg.Wait()
	fmt.Println("All tasks completed\n")
}
