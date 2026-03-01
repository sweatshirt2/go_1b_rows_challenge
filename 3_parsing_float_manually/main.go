package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

type stats struct {
	min, max, sum float64
	count int64
}

func main() {
	f, err := os.Open("cities.txt")
	if err != nil {
		panic(err)
	}
	defer f.Close()

	// Changed the line below to make a map with stats type pointer values for efficiency
	// Now we can just write on the retried value
	stationStats := make(map[string]*stats)
	defected := 0

	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := scanner.Text()
		station, tempStr, hasSemi := strings.Cut(line, ";")

		if !hasSemi {
			defected += 1
			continue
		}

		temp := myStrConv(tempStr)

		s, ok := stationStats[station]

		if !ok {
			stationStats[station] = &stats{
				min: temp,
				max: temp,
				sum: temp,
				count: 1,
			}
		} else {
			s.min = min(s.min, temp)
			s.max = max(s.max, temp)
			s.sum += temp
			s.count += 1
		}
	}

	stations := make([]string, 0, len(stationStats))
	for station := range stationStats {
		stations = append(stations, station)
	}

	// output_file, err := os.Create("processed_cities.txt")

	// if err != nil {
	// 	panic(err)
	// }

	output := bufio.NewWriter(os.Stdout)
	// output := bufio.NewWriter(output_file)

	fmt.Fprint(output, "{")
	for i, station := range stations {
		if i > 0 {
			fmt.Fprintf(output, "")
		}

		s := stationStats[station]
		fmt.Fprintf(output, "%s=%.1f-%.1f-%.1f\n", station, s.min, s.max, s.sum)
	}

	fmt.Fprint(output, "}\n")
	output.Flush()
}

func myStrConv(s string) float64 {
	isNegative := false
	i := 0

	if s[i] == '-' {
		isNegative = true
		i++
	}

	value := float64(s[i] - '0')
	i++

	if s[i] != '.' {
		value = value * 10 + float64(s[i] - '0')
		i++
	}

	i++

	value = value + float64(s[i] - '0') / 10
	if isNegative {
		return value * -1
	}

	return value
}
