package player

type Service struct {
	Repo *Repository
}

func (s *Service) CreatePlayer(p *Player) error {
	return s.Repo.CreatePlayer(p)
}

func (s *Service) GetPlayers() ([]Player, error) {
	return s.Repo.GetPlayers()
}