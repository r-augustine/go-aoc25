package d1

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"strconv"
)

func Run(file string) {
	r, err := os.Open(file)
	if err != nil {
		panic(err)
	}

	fmt.Println(crackSafe(r, 100))
}

func crackSafe(r io.ReadCloser, base int) int {
	defer r.Close()

	pass := 0
	count := 50

	scanner := bufio.NewScanner(r)
	// fmt.Println("start: ", count)
	for scanner.Scan() {
		line := scanner.Text()

		sign := line[:1]
		val, err := strconv.Atoi(line[1:])
		if err != nil {
			panic(err)
		}

		switch sign {
		case "L":
			count = wrap(count-val, base)
			// fmt.Println(line, count)
		case "R":
			count = wrap(count+val, base)
			// fmt.Println(line, count)
		}

		if count == 0 {
			pass++
		}
	}

	if err := scanner.Err(); err != nil {
		panic(err)
	}

	return pass
}

func wrap(val int, base int) int {
	return ((val % base) + base) % base
}
