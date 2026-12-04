package main

import "fmt"

// Aritimetica molecular (modulo) e estado atual
// O robo percorre uma sequencia cíclica de seis cores

// parte 2: Greedy algorithm
// Em cada movimento, escolher a cor disponível que proporciona a maior distância a partir da posição atual.

func main() {
	program := "yrrvoovroovyyvvrgvryrrygrryorrvrrovryroyyvoyrorgggoygrrrryyvrrryryogrovvgogvvvyvroroyrooygyyvyygyogyrvyyryyyogvrrygygyroygygrgyorgooyovgvvyrgyrygvgyogrvgrrvyrrgvovvvyyggorvvrryrygyrryyyyggoyyrgyyorvyororovygrrgvogyroogyrvrrrygyvryvryrvgrvggrrrrrrroryrvygrrvgryrvyygovgyyoyrrrvvrrrrvgryrrgyoorgrroyvvvgryyrryyyryyovvvoryvovoyrgryvvgrrggyrvryyvygvyrrrygyyoryrvrrrorryyryvvrggyygyoyvvgvgvvvovrvryvrrrrryvrrgryyvyvyryvovvoryvvgryvrorrrryrrvvyvororggrrvvrvggyvrvyrrvrroyyygryrgyvrroygoyygvvyvyvgrvgrvyovyrrryyoryvrrgoyoyyrrovryovryyoryyroggrrororyrrggovvyovyorrvrryyyorygyyrvrgroovyoyryvrgyorvvgvyryvvgrygyvyyrvovooyvyrvyyrryvvvyrvvyyyoyvvggygyvvrrrrorgyyvgroryvyyovroyrrvgvvvvvoorrvyvygvvyrrooryvvgyvyrrororvrgrogogyrrgvygorrggvyyyoyrrrrrrvyyvggvyyovrrvygyoggyyyoyyvgrvgroyvyvoovvryyyyyogvryvyvrvvvygorvrgvrovryroyoyyvvoyyogyrrrvryryryvyvyyyyyorgyyrgoyroyvovgyrryyrovgvggryvoggryrvrvrrrggyogyrrrrovrovyyyorrgyoygvvyyyvrrovggorgrvyroyyvvyrrrgvvyroryrovrrrggryvrrryoryyorroyyyyooroogvvovyvgrryrgoyoyyyyyvvgyovyrvroryyvrrrygoyryrrvorvyygvrvgyyrrvyroyy"

	result := calculateMaxDistance(program)

	fmt.Println("Max distance:", result)
}

func getWaypoints() map[rune]int {
	waypoint := map[rune]int{
		'r': 0,
		'o': 1,
		'y': 2,
		'g': 3,
		'b': 4,
		'v': 5,
	}
	return waypoint
}

func calculateDistance(current int, target int) int {
	distance := ((target - current + 5) % 6) + 1

	if distance == 0 {
		return 6
	}
	return distance
}

func calculateTotalDistance(program string) int {
	waypoints := getWaypoints()
	totalDistance := 0
	currentPosition := 0

	for _, instruction := range program {
		targetPosition := waypoints[instruction]

		distance := calculateDistance(currentPosition, targetPosition)
		totalDistance += distance
		currentPosition = targetPosition
	}

	return totalDistance
}

func countInstructions(program string) map[rune]int {
	frequency := make(map[rune]int)

	for _, instruction := range program {
		frequency[instruction]++
	}

	return frequency
}

func findBestInstruction(current int, remaining map[rune]int, waypoints map[rune]int) (rune, int, bool) {
	bestInstruction := rune(0)
	bestDistance := 0

	for color, position := range waypoints {
		if remaining[color] == 0 {
			continue
		}

		distance := calculateDistance(current, position)

		if distance > bestDistance {
			bestDistance = distance
			bestInstruction = color
		}
	}

	if bestInstruction == 0 {
		return 0, 0, false
	}

	return bestInstruction, bestDistance, true
}

func calculateMaxDistance(program string) int {
	waypoints := getWaypoints()
	remaining := countInstructions(program)

	totalDistance := 0
	currentPosition := 0

	for len(program) > 0 {
		instruction, distance, found := findBestInstruction(currentPosition, remaining, waypoints)

		if !found {
			break
		}

		totalDistance += distance
		currentPosition = waypoints[instruction]

		remaining[instruction]--
	}

	return totalDistance
}
