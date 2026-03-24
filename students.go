package main

func (app *application) createStudent(name, email string) error {
	query := `INSERT INTO students (name, email) VALUES ($1, $2)`
	_, err := app.db.Exec(query, name, email)
	return err
}

func (app *application) getStudents() ([]Student, error) {
	query := `SELECT id, name, email FROM students`

	rows, err := app.db.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var students []Student

	for rows.Next() {
		var s Student
		err := rows.Scan(&s.ID, &s.Name, &s.Email)
		if err != nil {
			return nil, err
		}
		students = append(students, s)
	}

	return students, nil
}
