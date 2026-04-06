package player

import "database/sql"

type Repository struct {
	DB *sql.DB
}

func (r *Repository) CreatePlayer(p *Player) error {
	query := `
		INSERT INTO players (first_name, last_name, email, ranking)
		VALUES ($1, $2, $3, $4)
		RETURNING id
	`

	return r.DB.QueryRow(query,
		p.FirstName,
		p.LastName,
		p.Email,
		p.Ranking,
	).Scan(&p.ID)
}

func (r *Repository) GetPlayers() ([]Player, error) {
	rows, err := r.DB.Query(`
		SELECT id, first_name, last_name, email, ranking
		FROM players
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var players []Player

	for rows.Next() {
		var p Player
		if err := rows.Scan(&p.ID, &p.FirstName, &p.LastName, &p.Email, &p.Ranking); err != nil {
			return nil, err
		}
		players = append(players, p)
	}

	return players, nil
}