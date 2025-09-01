package Models

import (
	"example.com/rest-api/DB"
	"time"
)

type Event struct {
	ID          int64
	Name        string    `binding:"required"`
	Description string    `binding:"required"`
	Location    string    `binding:"required"`
	DateTime    time.Time `binding:"required"`
	UserID      int
}

var events []Event

func (e Event) Save() error {
	query := `
INSERT INTO events (id, name, description, location, DateTime, user_id)
VALUES (? , ? ,? ,? ,? ,?)
`
	stmt, err := DB.DB.Prepare(query)
	if err != nil {
		panic(err)
	}
	result, err := stmt.Exec(e.ID, e.Name, e.Description, e.Location, e.DateTime, e.UserID)
	if err != nil {
		return err
	}
	id, err := result.LastInsertId()
	e.ID = int64(int(id))
	return err
}

func GetAllEvents() ([]Event, error) {
	query := `SELECT id, name, description, location, user_id,
       dateTime
FROM events
`
	rows, err := DB.DB.Query(query)
	if err != nil {
		return nil, err
	}

	defer rows.Close()
	var events []Event
	for rows.Next() {
		var event Event
		err = rows.Scan(&event.ID,
			&event.Name,
			&event.Description,
			&event.Location,
			&event.UserID,
			&event.DateTime)
		if err != nil {
			return nil, err
		}
		events = append(events, event)

	}

	return events, nil
}

func FindById(id int64) (Event, error) {
	query := `SELECT * FROM events WHERE id = ?`
	row := DB.DB.QueryRow(query, id)
	var event Event
	err := row.Scan(&event.ID, &event.Name, &event.Description, &event.Location, &event.UserID, &event.DateTime)
	if err != nil {
		return Event{}, err
	}
	return event, nil
}

func (event Event) Update() error {
	query := `UPDATE events SET name=? , description=? , location=? , DateTime=?  WHERE id = ?`
	stmt, err := DB.DB.Prepare(query)
	if err != nil {
		return err
	}
	defer stmt.Close()
	_, err = stmt.Exec(event.Name, event.Description, event.Location, event.DateTime, event.ID)
	return err
}

func (event Event) Delete() error {
	query := `DELETE FROM events WHERE id=?`
	stmt, err := DB.DB.Prepare(query)
	if err != nil {
		return err
	}
	defer stmt.Close()
	_, err = stmt.Exec(event.ID)
	return err
}
