package main

import (
	"fmt"
	"orderedMap/lib"
)

func main() {
	m := orderedmap.New()

	m.Set("foo1", 421)
	m.Set("foo2", 422)
	m.Set("foo3", 423)
	m.Set("foo4", 424)
	m.Set("foo5", 425)
	m.Set("foo6", 426)
	m.Set("foo7", 427)
	m.Set("foo8", 428)


	for i := 1; i <= m.Size() + 1; i++ {
		key := fmt.Sprintf("foo%d", i)
		v, ok := m.Get(key)
		fmt.Println(v, ok)
	}

	fmt.Println(m.Size())
}
