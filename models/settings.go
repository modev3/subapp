package models

import "golangapp/database"

func GetAllSettings() map[string]string {
	rows, err := database.DB.Query("SELECT key, value FROM settings")
	if err != nil {
		return map[string]string{}
	}
	defer rows.Close()

	settings := make(map[string]string)
	for rows.Next() {
		var k, v string
		if err := rows.Scan(&k, &v); err == nil {
			settings[k] = v
		}
	}
	return settings
}

func UpdateSettings(settings map[string]string) error {
	tx, err := database.DB.Begin()
	if err != nil {
		return err
	}

	stmt, err := tx.Prepare("INSERT INTO settings (key, value) VALUES (?, ?) ON CONFLICT(key) DO UPDATE SET value=excluded.value")
	if err != nil {
		tx.Rollback()
		return err
	}
	defer stmt.Close()

	for k, v := range settings {
		_, err := stmt.Exec(k, v)
		if err != nil {
			tx.Rollback()
			return err
		}
	}
	return tx.Commit()
}
