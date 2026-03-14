package goals

import (
	"devfocus/internal/db"
)

func SetGoal(activity string, minutes int) error {

	database := db.GetDB()

	query := `
	INSERT INTO goals(activity, target_minutes)
	VALUES (?, ?)
	ON CONFLICT(activity)
	DO UPDATE SET target_minutes = excluded.target_minutes
	`

	_, err := database.Exec(query, activity, minutes)

	return err
}

func GetGoals() (map[string]int, error) {

	database := db.GetDB()

	rows, err := database.Query(`
	SELECT activity, target_minutes
	FROM goals
	`)
	if err != nil {
		return nil, err
	}

	defer rows.Close()

	goals := make(map[string]int)

	for rows.Next() {

		var activity string
		var minutes int

		rows.Scan(&activity, &minutes)

		goals[activity] = minutes
	}

	return goals, nil
}
