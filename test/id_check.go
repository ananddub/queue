package main

import idgenerator "queue/internal/util/idgenrator"

func main() {
	timestampp, _, _ := idgenerator.Decode(211153729557745667)
	println(timestampp)
}
