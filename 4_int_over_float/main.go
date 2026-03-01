package main

import (
	"bufio"
	"fmt"
	"os"
)

type stats struct {
	min, max, sum int64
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
		station, temp, hasSemi := splitValues(line)

		if !hasSemi {
			defected += 1
			continue
		}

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
		fmt.Fprintf(
			output,
			"%s=%.1f-%.1f-%.1f\n",
			station,
			float64(s.min)/10,
			float64(s.max)/10,
			float64(s.sum)/10,
		)
	}

	fmt.Fprint(output, "}\n")
	output.Flush()
}

func splitValues(line string) (city string, temp int64, hasSemi bool) {
	end := len(line) - 1

	if end == -1 {
		return "", 0, false
	}

	if (line[end-3] == ';') {
		return line[:end-3], myStrConv(line[end-3:]), true
	}

	if (line[end-4] == ';') {
		return line[:end-4], myStrConv(line[end-4:]), true
	}

	if (line[end-5] == ';') {
		return line[:end-5], myStrConv(line[end-5:]), true
	}

	return "", 0, false
}

func myStrConv(s string) int64 {
	isNegative := false
	i := 0

	if s[i] == '-' {
		isNegative = true
		i++
	}

	value := int64(s[i] - '0')
	i++

	if s[i] != '.' {
		value = value * 10 + int64(s[i] - '0')
		i++
	}

	i++

	value = value + int64(s[i] - '0') / 10
	if isNegative {
		return value * -1
	}

	return value
}
