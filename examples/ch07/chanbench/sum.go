package chanbench

// 1つのgoroutineで順に足す
func SumSeq(xs []int) int {
	total := 0
	for _, x := range xs {
		total += x
	}
	return total
}

// 要素を1つずつchannelで渡し、workerが足す
func SumPerItem(xs []int, workers int) int {
	ch := make(chan int, 1024)
	results := make(chan int, workers)
	for i := 0; i < workers; i++ {
		go func() {
			total := 0
			for x := range ch {
				total += x
			}
			results <- total
		}()
	}
	for _, x := range xs {
		ch <- x
	}
	close(ch)

	total := 0
	for i := 0; i < workers; i++ {
		total += <-results
	}
	return total
}

// workerの数に切り分け、かたまりごとに足す
func SumChunked(xs []int, workers int) int {
	size := (len(xs) + workers - 1) / workers
	results := make(chan int, workers)
	count := 0
	for start := 0; start < len(xs); start += size {
		part := xs[start:min(start+size, len(xs))]
		count++
		go func() {
			results <- SumSeq(part)
		}()
	}

	total := 0
	for i := 0; i < count; i++ {
		total += <-results
	}
	return total
}
