package worker

import "sync"

type Job func()

type Pool struct {
	Workers int
	Jobs    chan Job
	wg      sync.WaitGroup
}

func NewPool(workers int) *Pool {
	return &Pool{
		Workers: workers,
		Jobs:    make(chan Job, 100),
	}
}
