package main
import ("encoding/csv"; "fmt"; "net"; "os"; "os/signal"; "syscall"; "time")
func main() {
	signal.Ignore(syscall.SIGPIPE)
	r := csv.NewReader(os.Stdin)
	ok, fail := 0, 0
	for row, err := r.Read(); err == nil; row, err = r.Read() {
		c, derr := net.DialTimeout("tcp", row[0], time.Second)
		if derr == nil { c.Close(); ok++ } else { fail++ }
	}
	fmt.Printf("ok=%d fail=%d\n", ok, fail)
}