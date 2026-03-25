package main

import (
	"fmt"
	"sync"
	"sync/atomic"
	"time"
)

func add(num *int) {
	*num += 10
}

func double(s *[]int) {
	for i := range *s {
		(*s)[i] *= 2
	}
}

// 编写一个程序，使用 go 关键字启动两个协程，一个协程打印从1到10的奇数，另一个协程打印从2到10的偶数。
func printOdd() {
	for i := 1; i <= 10; i += 2 {
		fmt.Printf("奇数: %d\n", i)
		time.Sleep(100 * time.Millisecond)
	}
}

func printEven() {
	for i := 2; i <= 10; i += 2 {
		fmt.Printf("偶数: %d\n", i)
		time.Sleep(100 * time.Millisecond)
	}
}

//设计一个任务调度器，接收一组任务（可以用函数表示），并使用协程并发执行这些任务，同时统计每个任务的执行时间

type Task func()

func scheduler(tasks []Task) {
	// 等待所有协程完成
	var wg sync.WaitGroup

	// 遍历所有任务
	for i, task := range tasks {
		// 每启动一个协程，计数器+1
		wg.Add(1)

		// 启动协程执行任务
		go func(taskID int, t Task) {
			// 任务结束自动-1
			defer wg.Done()
			// 记录开始时间
			start := time.Now()
			fmt.Printf("任务 %d 开始执行\n", taskID)
			// 执行任务
			t()
			// 计算执行耗时
			cost := time.Since(start)
			fmt.Printf("任务 %d 执行完成，耗时：%s\n", taskID, cost)
		}(i+1, task)
	}

	wg.Wait() // 阻塞，直到所有任务执行完
	fmt.Println("\n所有任务执行完毕！")
}
func task1() {

	time.Sleep(time.Millisecond * 100)
}

// 测试任务2
func task2() {
	time.Sleep(time.Millisecond * 200)
}

//定义一个 Shape 接口，包含 Area() 和 Perimeter() 两个方法。
//然后创建 Rectangle 和 Circle 结构体，实现 Shape 接口。
//在主函数中，创建这两个结构体的实例，并调用它们的 Area() 和 Perimeter() 方法。

type Shape interface {
	Area() float64
	Perimeter() float64
}

type Rectangle struct {
	Width  float64
	Height float64
}

func (r Rectangle) Area() float64 {
	return r.Width * r.Height
}

func (r Rectangle) Perimeter() float64 {
	return (r.Width + r.Height) * 2
}

type Circle struct {
	Radius float64
}

func (c Circle) Area() float64 {
	p := 3.14
	return p * c.Radius * c.Radius
}

func (c Circle) Perimeter() float64 {
	p := 3.14
	return 2 * p * c.Radius
}

//使用组合的方式创建一个 Person 结构体，包含 Name 和 Age 字段，
//再创建一个 Employee 结构体，组合 Person 结构体并添加 EmployeeID 字段。
//为 Employee 结构体实现一个 PrintInfo() 方法，输出员工的信息

type Person struct {
	Name string
	Age  int
}

type Employee struct {
	Person
	EmployeeID int
}

func (e Employee) PrintInfo() {
	fmt.Printf("姓名：%s\n", e.Name)
	fmt.Printf("年龄：%d\n", e.Age)
	fmt.Printf("编号：%d\n", e.EmployeeID)
}

//编写一个程序，使用通道实现两个协程之间的通信。
//一个协程生成从1到10的整数，并将这些整数发送到通道中，
//另一个协程从通道中接收这些整数并打印出来。

func generate(ch chan int) {
	// 循环发送 1 到 10
	for i := 1; i <= 10; i++ {
		ch <- i
	}
	close(ch)
}

func printNumbers(ch chan int) {
	for num := range ch {
		fmt.Printf("接收数字：%d\n", num)
	}
}

//实现一个带有缓冲的通道，生产者协程向通道中发送100个整数，
//消费者协程从通道中接收这些整数并打印。

func producer(ch chan int, wg *sync.WaitGroup) {
	defer wg.Done()

	// 发送 1 到 100
	for i := 1; i <= 100; i++ {
		ch <- i
	}

	// 发送完毕，关闭通道
	close(ch)
	fmt.Println("发送完成")
}

func consumer(ch chan int, wg *sync.WaitGroup) {
	defer wg.Done()

	// 循环读取通道数据
	for num := range ch {
		fmt.Printf("消费者消费：%d\n", num)
	}
}

//编写一个程序，使用 sync.Mutex 来保护一个共享的计数器。启动10个协程，
//每个协程对计数器进行1000次递增操作，最后输出计数器的值。

type Counter struct {
	mu    sync.Mutex
	count int
}

func (c *Counter) Increment() {
	c.mu.Lock()
	c.count++
	c.mu.Unlock()
}

func (c *Counter) Value() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.count
}

//使用原子操作（ sync/atomic 包）实现一个无锁的计数器。
//启动10个协程，每个协程对计数器进行1000次递增操作，最后输出计数器的值。

var count int64

func add2() int64 {
	atomic.AddInt64(&count, 1)
	return count
}

func main() {
	var wg sync.WaitGroup
	for i := 0; i < 10; i++ {
		wg.Add(1) // 每启动一个协程，等待数+1
		go func() {
			defer wg.Done() // 协程结束，等待数-1

			// 每个协程执行 1000 次自增
			for j := 0; j < 1000; j++ {
				add2() // 原子自增，无锁
			}
		}()
	}

	wg.Wait() // 阻塞，直到所有协程执行完毕
	fmt.Println("结果：", count)

	/*var wg sync.WaitGroup
	c := &Counter{count: 0}

	for i := 0; i < 10; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < 1000; j++ {
				c.Increment()
			}
		}()
	}
	// 等待所有协程结束
	wg.Wait()
	fmt.Println("结果：", c.Value())*/

	/*//10个缓冲区
	ch := make(chan int, 10)
	// 使用 WaitGroup 等待协程结束
	var wg sync.WaitGroup

	// 启动 生产者 和 消费者
	wg.Add(2)
	go producer(ch, &wg)
	go consumer(ch, &wg)

	// 等待所有协程执行完毕
	wg.Wait()

	fmt.Println("结束")*/

	/*ch := make(chan int)
	go generate(ch)
	go printNumbers(ch)
	time.Sleep(5 * time.Second)*/

	/*var emp2 Employee
	emp2.Name = "李四" // 直接给组合的字段赋值
	emp2.Age = 30
	emp2.EmployeeID = 1002
	emp2.PrintInfo()*/

	/*rect := Rectangle{Width: 10, Height: 5}
	circle := Circle{Radius: 3}

	// 直接调用方法
	fmt.Println("矩形面积：", rect.Area())
	fmt.Println("矩形周长：", rect.Perimeter())

	fmt.Println("圆形面积：", circle.Area())
	fmt.Println("圆形周长：", circle.Perimeter())*/

	/*	taskList := []Task{task1, task2}

		fmt.Println("开始执行任务调度器..\n")
		scheduler(taskList)*/

	/*// 启动两个协程
	go printOdd()
	go printEven()

	time.Sleep(2 * time.Second)
	fmt.Println("程序结束")*/

	/*value := 10
	add(&value)
	fmt.Println("修改后的值：", value)
	nums := []int{1, 2, 3}
	// 传递切片的地址（切片指针）
	double(&nums)
	// 原始切片已被修改
	fmt.Println("修改后切片：", nums)*/
}
