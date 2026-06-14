package main

import (
	"fmt"
	"time"
	"sync"
)

var waitGroup sync.waitGroup
var dbData = [5]string{"id1", "id2", "id3", "id4", "id5"}

func main() 