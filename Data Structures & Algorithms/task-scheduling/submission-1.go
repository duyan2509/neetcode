func leastInterval(tasks []byte, n int) int {
    freqs:=make(map[byte]int)
	maxF:=0
    for _,t:= range tasks{
        freqs[t]++
		if freqs[t]>maxF{
			maxF=freqs[t]
		}
	}

    idle:=0
	if n+1>len(freqs) {
		idle+=(maxF-1)*(n+1-len(freqs))
	} else {
		return len(tasks)
	}
	for _, f := range freqs{
		if maxF!=f{
			idle+=maxF-1-f
		}
    }
    return len(tasks)+idle 
}


