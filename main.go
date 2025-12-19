package main

import (
	"fmt"
	gohttplib "goway/internal/client"
	"goway/internal/logger"
	"goway/internal/storage"
	"math/rand"
	"time"
)

// func useStorageGet(store storage.Storage, key string) ([]byte, error) {
// 	data, err := store.Load(key)
// 	if err != nil {
// 		// 🔸 Error wrapping: annotating the original error
// 		//    with the message “get failed” and preserving it for
// 		//    inspection via errors.Is or errors.As.
// 		return nil, fmt.Errorf("get failed: %w", err)
// 	}
// 	return data, nil
// }

func fetch(ch chan string) {
	time.Sleep(2 * time.Second)
	ch <- "done"
}

func worker(id int, out chan<- int) {
	// do some work…
	time.Sleep(time.Duration(rand.Intn(3)) * time.Second)
	out <- id
}

func main() {
	online := storage.NewOnlineStore("https://jsonplaceholder.typicode.com", gohttplib.WithBearerToken("aiohsfnals"), gohttplib.WithTimeOut(time.Second*2))
	local := storage.NewLocalStore("./data")
	log_ := logger.NewLogger("APP")
	store := storage.NewStorageService(local, online, log_)

	data, err := store.Get("foo")

	if err != nil {
		log_.Log(err.Error())
	}

	log_.Log(string(data))

	// OnlineStore := storage.NewService(online)
	// LocalStore := storage.NewService(local)
	// data, err := useStorageGet(local, "foo")
	// data, err := LocalStore.Get("foo")
	// if errors.Is(err, storage.ErrNotFound) {
	// 	// handle missing key
	// 	local.Logger.Log("Not Found")
	// }

	// if err != storage.ErrNotFound {
	// 	// handle erro

	// }

	// if len(data) == 0 {
	// 	// data, err = useStorageGet(online, "foo") // not in cache
	// 	data, err = OnlineStore.Get("foo") // not in cache
	// 	if err != nil {
	// 		online.Logger.Log(err.Error())
	// 	}
	// 	local.Logger.Log(string(data))

	// }

	// hetero
	//    stores := []Storage{local, online}
	// for _, s := range stores {
	//     s.Save("foo", []byte("bar"))
	//     s.Load("foo")
	// }

	/**
		Block on send until a receiver is ready

	Block on receive until a sender arrives
		**/

	ch := make(chan string) // unbuffered

	go func() {
		ch <- "hello" // blocks until someone receives
	}()

	msg := <-ch      // blocks until someone sends
	fmt.Println(msg) // "hello"

	// buffered channels

	ch2 := make(chan int, 3) // capacity 3

	ch2 <- 1 // no block
	ch2 <- 2 // no block
	ch2 <- 3 // no block
	// ch <- 4 // would block here (buffer full)

	fmt.Println(<-ch2) // 1
	fmt.Println(<-ch2) // 2
	// 2 new spaces opened

	// time out

	ch3 := make(chan string)
	go fetch(ch3)

	select {
	case msg := <-ch3:
		fmt.Println("received:", msg)
	case <-time.After(1 * time.Second):
		fmt.Println("timeout waiting for fetch")
	}

	// workers fan fan out

	out := make(chan int, 3)
	for i := 1; i <= 3; i++ {
		go worker(i, out)
	}

	for i := 0; i < 3; i++ {
		select {
		case id := <-out:
			fmt.Println("worker", id, "finished")
		case <-time.After(2 * time.Second):
			fmt.Println("timed out waiting for a worker")
		}
	}

	//You spin up 3 workers (fan-in) sending into out
}
