package models

import (
	"time"

	"example.com/rest-api/db"
)

type Event struct {
	Id          int64
	Name        string
	Description string
	DateTime    time.Time
	Location    string
	UserId      int64
}

var events = []Event{}

func (e *Event) Save() error {
	query := "INSERT INTO events(name, description, date_time, location, user_id) VALUES(?, ?, ?, ?, ?)"
	stmt, err := db.DB.Prepare(query)
	if err != nil {
		panic("could not prepare statement.")
	}
	defer stmt.Close()
	result, err := stmt.Exec(e.Name, e.Description, e.DateTime, e.Location, e.UserId)
	if err != nil {
		return err
	}
	id, err := result.LastInsertId()
	e.Id = id
	return err
}

func GetAllEvents() ([]Event, error) {
	var events []Event
	rows, err := db.DB.Query("SELECT id, name, description, date_time, location, user_id FROM events")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var event Event
		if err := rows.Scan(&event.Id, &event.Name, &event.Description, &event.DateTime, &event.Location, &event.UserId); err != nil {
			return nil, err
		}
		events = append(events, event)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return events, nil
}

func GetEventByID(id int64) (*Event, error) {
	query := "SELECT id, name, description, date_time, location, user_id FROM events WHERE id = ?"
	row := db.DB.QueryRow(query, id)

	var event Event
	err := row.Scan(
		&event.Id,
		&event.Name,
		&event.Description,
		&event.DateTime,
		&event.Location,
		&event.UserId,
	)
	if err != nil {
		return nil, err
	}

	return &event, nil
}

func (event Event) Update() error {
	query := `
	UPDATE events
	SET name = ?, location = ?, description = ?, date_time = ?
	WHERE id = ?
	`
	stmt, err := db.DB.Prepare(query)
	if err != nil {
		return err
	}
	defer stmt.Close()

	_, err = stmt.Exec(event.Name, event.Location, event.Description, event.DateTime, event.Id)
	return err
}

func (event Event) Delete() error {
	query := "DELETE FROM events WHERE id = ?"
	stmt, err := db.DB.Prepare(query)

	if err != nil {
		return err
	}

	defer stmt.Close()

	_, err = stmt.Exec(event.Id)
	return err
}

func (e *Event) Register(userId int64) error {
	query := "INSERT INTO registrations(event_id, user_id) VALUES(?, ?)"
	stmt, err := db.DB.Prepare(query)
	if err != nil {
		return err
	}
	defer stmt.Close()

	_, err = stmt.Exec(e.Id, userId)
	return err
}

func (e *Event) CancelRegistration(userId int64) error {
	query := "DELETE FROM registrations WHERE event_id = ? AND user_id = ?"
	stmt, err := db.DB.Prepare(query)
	if err != nil {
		return err
	}
	defer stmt.Close()

	_, err = stmt.Exec(e.Id, userId)
	return err
}

func (e *Event) IsUserRegistered(userId int64) (bool, error) {
	query := "SELECT COUNT(*) FROM registrations WHERE event_id = ? AND user_id = ?"
	row := db.DB.QueryRow(query, e.Id, userId)

	var count int
	err := row.Scan(&count)
	if err != nil {
		return false, err
	}

	return count > 0, nil
}
