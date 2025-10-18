package main

type Player struct {
	Name    string
	Goals   int
	Misses  int
	Assists int
	Rating  float64
}

func (p *Player) calculateRating() {
	rating := float64(p.Goals) + float64(p.Assists)/2
	if p.Misses != 0 {
		rating /= float64(p.Misses)
	}
	p.Rating = rating
}

func NewPlayer(name string, goals, misses, assists int) Player {
	p := Player{name, goals, misses, assists, 0}
	p.calculateRating()
	return p
}

func goalsSort(players []Player) []Player {
	for i := 0; i < len(players); i++ {
		for j := i + 1; j < len(players); j++ {
			if players[i].Goals < players[j].Goals {
				players[i], players[j] = players[j], players[i]
			} else if players[i].Goals == players[j].Goals {
				if players[i].Name > players[j].Name {
					players[i], players[j] = players[j], players[i]
				}
			}
		}
	}
	return players
}

func ratingSort(players []Player) []Player {
	for i := 0; i < len(players); i++ {
		for j := i + 1; j < len(players); j++ {
			if players[i].Rating < players[j].Rating {
				players[i], players[j] = players[j], players[i]
			} else if players[i].Rating == players[j].Rating {
				if players[i].Name > players[j].Name {
					players[i], players[j] = players[j], players[i]
				}
			}
		}
	}
	return players
}

func gmSort(players []Player) []Player {
	p1, p2 := 0.0, 0.0
	for i := 0; i < len(players); i++ {
		for j := i + 1; j < len(players); j++ {
			p1 = float64(players[i].Goals)
			if players[i].Misses != 0 {
				p1 /= float64(players[i].Misses)
			}
			p2 = float64(players[j].Goals)
			if players[j].Misses != 0 {
				p2 /= float64(players[j].Misses)
			}
			if p1 < p2 {
				players[i], players[j] = players[j], players[i]
			} else if p1 == p2 {
				if players[i].Name > players[j].Name {
					players[i], players[j] = players[j], players[i]
				}
			}
		}
	}
	return players
}

