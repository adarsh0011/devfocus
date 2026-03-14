package activities

import (
	"devfocus/internal/db"
)

func AddActivity(name string) error {

	database := db.GetDB()

	query := `
	INSERT INTO activities(name)
	VALUES (?)
	`

	_, err := database.Exec(query, name)

	return err
}

func ListActivities() ([]string, error) {

	database := db.GetDB()

	rows, err := database.Query(`SELECT name FROM activities`)
	if err != nil {
		return nil, err
	}

	defer rows.Close()

	var list []string

	for rows.Next() {
		var name string
		rows.Scan(&name)
		list = append(list, name)
	}

	return list, nil
}

func RemoveActivity(name string) error {

	database := db.GetDB()

	_, err := database.Exec(
		`DELETE FROM activities WHERE name = ?`,
		name,
	)

	return err
}
