// free signals: https://194-242-56-10.sslip.io/m/gh
package main

import "time"

func main(){
	go http_example()
	go websocket_example()
	time.Sleep(time.Second*1000000)
}