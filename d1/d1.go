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

	defer r.Close()

	fmt.Println(crackSafe(r))
}

func crackSafe(r io.ReadCloser) int {
	pass := 0
	count := 50

	scanner := bufio.NewScanner(r)
	for scanner.Scan() {
		line := scanner.Text()

		sign := line[:1]
		val, err := strconv.Atoi(line[1:])
		if err != nil {
			panic(err)
		}

		switch sign {
		case "L":

			for i := 0; i < val; i++ {
				count -= 1

				if count == 0 {
					pass++
				}

				if count < 0 {
					count = 99
				}
			}

			if count == 0 {
				continue
			}
		case "R":

			for i := 0; i < val; i++ {
				count += 1
				if count > 99 {
					count = 0
				}

				if count == 0 {
					pass++
				}
			}

			if count == 0 {
				continue
			}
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
