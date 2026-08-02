package pokeapi

type pokestruct struct {
	Count    int
	Next     *string
	Previous *string
	Results  []struct {
		Name string
		URL  string
	}
}
type pokemonstruct struct {
	PokemonEncounters []struct {
		Pokemon struct {
			Name string
			URL  string
		}
	} `json:"pokemon_encounters"`
}
type PokemonCatch struct {
	BaseExperience int `json:"base_experience"`
	Name           string
	Height         int
	Weight         int
	Stats          []struct {
		BaseStat int `json:"base_stat"`
		Stat     struct {
			Name string
		} `json:"stat"`
	}
	Types []struct {
		Type struct {
			Name string
		}
	}
}
