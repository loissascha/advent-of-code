package main

import (
	"errors"
	"fmt"
	"slices"
)

const streetStr = "roygbv"

const input = "yggvgoyggrgovrgvvogyyvvryyggygvgvvogovyovoggrrvvrovgyvyovyooggyvrgvgvrggggvrrvoggvoyogvvgvygyvgvvgyvyrgggrvggovrgvogrvrovgroorgovgggyyvoygrovyroygogogryvvgrvrroyvovyoyvvovyyogyyogvgvogvvgvgyrgvooyryrgovyvygyyrrvvvyoygyoyovyvgoryyrggvyooovgyvyoggvovyyvgororrrygorgyogggvryyryvgoorgvoyryyovgyvygogogvyvrvygrryogryoyggggryrgroorvvgrygovyvyyvgrrygvorgvooygygovrvvyoggvrgryvvvgvvgvgrgrvoygogvvvyvgvrrygvovvyyvgggvvorgoogvgyggyvvrovygyyorgvgvyoyvyvrorgryyvvogygggovggovvvggyoggvvgvgvgvvoovvovryvvvovgovgrvgooyovgoggyogvrgvgrygyyooorgogoovvyovvvoygvygygoygovgoyogvgogygovgvyggvgvgooyrrvgvggrvvgyyyyygrggvovrvgoryooyrggovvgvoogrygygorvrrrgovvyvvvogygyvygrgrgoyrvgvvrygyyogvrrgoyryrvrvyoyggyrgggyvgorvgyoggvoyvrvvorygovvygovvovvogyovvrvyogvyyrogyvvggvvygooyvggvgvvyvgoovvoggvgrvrgoyoyyovyvyoyoyvyggorvogyogyvyyyyyoygvrgggyrvgvgovyrvgogoorovgvvvgvryovgyvyvyoryoyggogorygvyrgooyvvgryyyrvyvvrgvgoorggvvgrvvgovoyvgyogvoggovoovgvgygvrvovyyovogoyvrvvgoyyovgvygvogyvvvgyyvrrrgryoyvogvvgyovovygvgggvyrggrvvvovrrorvvrgovvoorygvvvrggvgrvrgogooryooggogvoyvy"

func main() {
	street, err := generateStreet(streetStr)
	if err != nil {
		panic(err)
	}
	fmt.Println("street: ", street)

	distance, err := calculateDistance(street, input)
	if err != nil {
		panic(err)
	}
	fmt.Println("distance: ", distance)
}

func calculateDistance(street map[rune]pos, input string) (int, error) {

	input = fmt.Sprintf("%s%s", string(streetStr[0]), input)

	count := 0
	for i, r := range input {
		currentPos, exists := street[r]
		if !exists {
			return 0, errors.New("invalid position")
		}
		if len(input) > i+1 {
			nextR := input[i+1]
			distance, exists := currentPos.distanceToNext[rune(nextR)]
			if !exists {
				return 0, errors.New("invalid position (2)")
			}
			fmt.Println("from:", string(r), "to:", string(nextR), "distance:", distance)
			count += distance
		}
	}
	return count, nil
}

type pos struct {
	distanceToNext map[rune]int
}

func generateStreet(section string) (map[rune]pos, error) {
	result := make(map[rune]pos)

	street := getSectionSlice(section)

	// TODO: make this more pretty
	for i1, r := range street {
		p := pos{
			distanceToNext: make(map[rune]int),
		}
		for _, r2 := range street {
			_, exists := p.distanceToNext[r2]
			if exists {
				return nil, errors.New("this should not be possible??")
			}

			found := false
			count := 1
			for i := i1 + 1; i < len(street); i++ {
				n := street[i]
				if n == r2 {
					p.distanceToNext[r2] = count
					found = true
					break
				}
				count++
			}
			if found {
				continue
			}
			for i := 0; i < i1; i++ {
				n := street[i]
				if n == r2 {
					p.distanceToNext[r2] = count
					found = true
					break
				}
				count++
			}
			if found {
				continue
			}
			p.distanceToNext[r2] = len(street)
		}
		result[r] = p
	}

	return result, nil
}

func getSectionSlice(input string) []rune {
	result := make([]rune, 0)
	for _, r := range input {
		result = append(result, r)
	}
	return result
}

func getIndividiualRunes(input string) []rune {
	result := make([]rune, 0)
	for _, r := range input {
		i := slices.Index(result, r)
		if i != -1 {
			continue
		}
		result = append(result, r)
	}
	return result
}
