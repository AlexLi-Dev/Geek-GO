// Author: Lutong.li
package channel

import (
	"fmt"
	"runtime"
	"sync"
	"testing"
	"time"
)

func TestChannel(t *testing.T) {

	// var chv1 chan struct{}{}

	ch1 := make(chan int)    // 不带容量
	ch2 := make(chan int, 2) // 带容量， 容量固定，不会变

	go func() {
		time.Sleep(1 * time.Second)
		ch1 <- 1
		ch2 <- 2
		ch2 <- 3
	}()
	defer close(ch1)
	defer close(ch2)
	fmt.Println(<-ch1)
	if val, ok := <-ch2; !ok {
		fmt.Println("channel closed")
	} else {
		fmt.Println("channel value:", val)
	}
	if val, ok := <-ch2; !ok {
		fmt.Println("channel closed")
	} else {
		fmt.Println("channel value:", val)
	}

}

func TestChannel2(t *testing.T) {

	// var chv1 chan struct{}{}

	ch1 := make(chan int, 1) // 不带容量
	ch2 := make(chan int, 2) // 带容量， 容量固定，不会变

	ch1 <- 1
	ch2 <- 2
	ch2 <- 3
	defer close(ch1)
	defer close(ch2)
	fmt.Println(<-ch1)
	fmt.Println(<-ch2)
	fmt.Println(<-ch2)

}

func TestChannel3(t *testing.T) {

	// var chv1 chan struct{}{}

	ch1 := make(chan int, 1) // 不带容量
	ch2 := make(chan int, 2) // 带容量， 容量固定，不会变

	var wg sync.WaitGroup
	wg.Add(2)
	go func() {
		defer close(ch1)
		defer close(ch2)
		defer wg.Done()
		ch1 <- 1
		ch2 <- 2
		ch2 <- 3

	}()
	go func() {
		defer wg.Done()
		fmt.Println(<-ch1)
		fmt.Println(<-ch2)
		fmt.Println(<-ch2)
	}()
	wg.Wait()
}

func TestChannel4(t *testing.T) {
	ch1 := make(chan int, 1)
	ch1 <- 1
	val, ok := <-ch1
	t.Log(val, ok)
	close(ch1)
	//close(ch1) //panic: close of closed channel [recovered, repanicked]
	val, ok = <-ch1
	t.Log(val, ok)
	//ch1 <- 1  //panic: send on closed channel [recovered, repanicked]
}

type Mystruct struct {
	ch        chan struct{}
	closeOnce sync.Once
}

func (m *Mystruct) Close() error {
	m.closeOnce.Do(func() {
		close(m.ch)
	})
	return nil
}

func TestChannel5(t *testing.T) {
	var my1 = &Mystruct{}
	my1.ch = make(chan struct{}, 1)
	my1.ch <- struct{}{}
	my1.Close()
	my1.Close()
	val, ok := <-my1.ch
	t.Log(val, ok)
	val, ok = <-my1.ch
	t.Log(val, ok)

}

func TestChannel6(t *testing.T) {
	ch1 := make(chan int)
	go func() {
		defer close(ch1)
		for i := 1; i <= 10; i++ {
			ch1 <- i
			time.Sleep(1 * time.Second)
		}
	}()
	for val := range ch1 {
		fmt.Println(val)
	}

	t.Log("chanel closed")
	fmt.Println("go routines ", runtime.NumGoroutine())
}

func TestChannel7(t *testing.T) {
	ch1 := make(chan int, 1)
	ch2 := make(chan int, 2)

	go func() {
		time.Sleep(1 * time.Second)
		ch1 <- 123

	}()

	select {
	case val := <-ch1:
		ch2 <- val
		t.Log(val)
	case val := <-ch2:
		t.Log(val)
	}
}
