package main

func (app *application) createCourse(title, code string) error {
	query := `INSERT INTO courses (title, code) VALUES ($1, $2)`
	_, err := app.db.Exec(query, title, code)
	return err
}

func (app *application) getCourses() ([]Course, error) {
	query := `SELECT id, title, code FROM courses`

	rows, err := app.db.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var courses []Course

	for rows.Next() {
		var c Course
		err := rows.Scan(&c.ID, &c.Title, &c.Code)
		if err != nil {
			return nil, err
		}
		courses = append(courses, c)
	}

	return courses, nil
}
