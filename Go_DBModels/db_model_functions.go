package db_models

import (
	"database/sql"
	"fmt"
	"strings"
)

// ===== REVIEWS =====
func GetReviewsByClothesID(db *sql.DB, id int) ([]Review, error) {
	rows, err := db.Query("SELECT id, clothes_id, review, author FROM reviews WHERE clothes_id = ?", id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var reviews []Review
	for rows.Next() {
		var r Review
		if err := rows.Scan(&r.ID, &r.Clothes_ID, &r.Review, &r.Author); err != nil {
			return nil, err
		}
		reviews = append(reviews, r)
	}

	return reviews, nil
}

// ===== IMAGES =====
func GetSomeSources(db *sql.DB, id int) ([]ImgCloth, error) {
	rows, err := db.Query("SELECT id, clothes_id, src FROM img_sources WHERE clothes_id = ?", id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var sources []ImgCloth
	for rows.Next() {
		var img ImgCloth
		if err := rows.Scan(&img.ID, &img.ClothesId, &img.Src); err != nil {
			return nil, err
		}
		sources = append(sources, img)
	}

	return sources, nil
}

// ===== CLOTHES BY ID =====
func GetClothesById(db *sql.DB, id int) (*Clothes, error) {
	row := db.QueryRow("SELECT id, name, size, description, color, price FROM clothes WHERE id = ?", id)

	var c Clothes
	if err := row.Scan(&c.ID, &c.Name, &c.Size, &c.Description, &c.Color, &c.Price); err != nil {
		return nil, err
	}

	// Подгружаем картинки
	imgs, _ := GetSomeSources(db, c.ID)
	for _, img := range imgs {
		c.Images = append(c.Images, img.Src)
	}

	return &c, nil
}

// ===== CLOTHES BY NAME =====
func GetAllClothesByName(db *sql.DB, name string) ([]Clothes, error) {
	rows, err := db.Query("SELECT id, name, size, description, color FROM clothes WHERE name = ?", name)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var clothes []Clothes
	for rows.Next() {
		var c Clothes
		if err := rows.Scan(&c.ID, &c.Name, &c.Size, &c.Description, &c.Color, &c.Price); err != nil {
			return nil, err
		}

		// подгружаем картинки
		imgs, _ := GetSomeSources(db, c.ID)
		for _, img := range imgs {
			c.Images = append(c.Images, img.Src)
		}

		clothes = append(clothes, c)
	}

	return clothes, nil
}

// ===== PRODUCT DATA BY IDS =====
func GetProductData(db *sql.DB, idArr []int) ([]Clothes, error) {
	var results []Clothes
	if len(idArr) == 0 {
		return results, nil
	}

	placeholders := make([]string, len(idArr))
	args := make([]interface{}, len(idArr))
	for i, v := range idArr {
		placeholders[i] = "?"
		args[i] = v
	}

	query := fmt.Sprintf(
		"SELECT id, name, size, color, description, price FROM clothes WHERE id IN (%s)",
		strings.Join(placeholders, ","),
	)

	rows, err := db.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var c Clothes
		if err := rows.Scan(&c.ID, &c.Name, &c.Size, &c.Color, &c.Description, &c.Price); err != nil {
			return nil, err
		}
		// картинки
		imgs, _ := GetSomeSources(db, c.ID)
		for _, img := range imgs {
			c.Images = append(c.Images, img.Src)
		}
		results = append(results, c)
	}

	return results, nil
}