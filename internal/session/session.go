package session

import (
	"fmt"
	"time"

	"devfocus/internal/db"
)

/*
StartSession begins a new activity session.
It prevents starting a new session if one is already running.
*/
func StartSession(activity string) error {

	database := db.GetDB()

	// Check if a session is already running
	checkQuery := `
	SELECT id FROM sessions
	WHERE end_time IS NULL
	LIMIT 1
	`

	row := database.QueryRow(checkQuery)

	var existingID int
	err := row.Scan(&existingID)

	if err == nil {
		return fmt.Errorf("another session is already running")
	}

	// Insert new session
	insertQuery := `
	INSERT INTO sessions(activity, start_time)
	VALUES (?, ?)
	`

	_, err = database.Exec(insertQuery, activity, time.Now())
	if err != nil {
		return err
	}

	fmt.Println("Tracking started for:", activity)

	return nil
}

/*
StopSession ends the currently running session
and calculates duration in minutes.
*/
func StopSession() error {

	database := db.GetDB()

	query := `
	SELECT id, start_time
	FROM sessions
	WHERE end_time IS NULL
	ORDER BY start_time DESC
	LIMIT 1
	`

	row := database.QueryRow(query)

	var id int
	var start time.Time

	err := row.Scan(&id, &start)
	if err != nil {
		return fmt.Errorf("no active session")
	}

	end := time.Now()

	duration := int(end.Sub(start).Minutes())

	// Ensure at least 1 minute duration
	if duration == 0 {
		duration = 1
	}

	update := `
	UPDATE sessions
	SET end_time = ?, duration = ?
	WHERE id = ?
	`

	_, err = database.Exec(update, end, duration, id)
	if err != nil {
		return err
	}

	fmt.Println("Session ended")
	fmt.Println("Duration:", duration, "minutes")

	return nil
}

/*
GetTodayStats returns total duration per activity for today.
*/
func GetTodayStats() (map[string]int, error) {

	database := db.GetDB()

	query := `
	SELECT activity, SUM(duration)
	FROM sessions
	WHERE date(start_time) = date('now','localtime')
	AND duration IS NOT NULL
	GROUP BY activity
	`

	rows, err := database.Query(query)
	if err != nil {
		return nil, err
	}

	defer rows.Close()

	stats := make(map[string]int)

	for rows.Next() {

		var activity string
		var duration int

		err := rows.Scan(&activity, &duration)
		if err != nil {
			return nil, err
		}

		stats[activity] = duration
	}

	return stats, nil
}
/* GetHeatmapData shows heatmap and streaks just like github */

func GetHeatmapData() (map[string]int, error) {

	database := db.GetDB()

	query := `
	SELECT date(start_time), SUM(duration)
	FROM sessions
	WHERE duration IS NOT NULL
	GROUP BY date(start_time)
	ORDER BY date(start_time)
	`

	rows, err := database.Query(query)
	if err != nil {
		return nil, err
	}

	defer rows.Close()

	data := make(map[string]int)

	for rows.Next() {

		var date string
		var duration int

		err := rows.Scan(&date, &duration)
		if err != nil {
			return nil, err
		}

		data[date] = duration
	}

	return data, nil
}
