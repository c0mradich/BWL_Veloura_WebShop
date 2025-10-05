package main

import (
	"BWL_Veloura_Landing/Go_DBModels"
	"BWL_Veloura_Landing/JWT_utils"
	"database/sql"
	"encoding/json"
	"html/template"
	"log"
	"mime"
	"net/http"
	"path/filepath"
	"strconv"

	"github.com/go-chi/chi/v5"
	_ "github.com/mattn/go-sqlite3"
	"fmt"
)

func main() {
	db, err := sql.Open("sqlite3", "./clothes.db")
	if err != nil {
		log.Fatal("Ошибка открытия базы:", err)
	}
	defer db.Close()

	// Таблицы
	_, err = db.Exec(`
        CREATE TABLE IF NOT EXISTS clothes (
            id INTEGER PRIMARY KEY AUTOINCREMENT,
            name TEXT NOT NULL,
            size TEXT NOT NULL,
            description TEXT,
            color TEXT NOT NUL,
			price TEXT NOT NULL
        )
    `)
	_, err = db.Exec(`
        CREATE TABLE IF NOT EXISTS img_sources (
            id INTEGER PRIMARY KEY AUTOINCREMENT,
            clothes_id INTEGER NOT NULL,
            src TEXT NOT NULL,
            FOREIGN KEY (clothes_id) REFERENCES clothes(id) ON DELETE CASCADE
        )
    `)
	_, err = db.Exec(`
        CREATE TABLE IF NOT EXISTS users(
            id INTEGER PRIMARY KEY AUTOINCREMENT,
            name TEXT,
            password TEXT
        )
    `)
	_, err = db.Exec(`
        CREATE TABLE IF NOT EXISTS reviews (
            id INTEGER PRIMARY KEY AUTOINCREMENT,
            clothes_id INTEGER NOT NULL,
            author TEXT,
            review TEXT,
            FOREIGN KEY (clothes_id) REFERENCES clothes(id) ON DELETE CASCADE
        )
    `)
	if err != nil {
		log.Fatal("Ошибка создания таблиц:", err)
	}

	r := chi.NewRouter()

	// ===== STATIC =====
	r.Get("/static/*", func(w http.ResponseWriter, r *http.Request) {
		path := "." + r.URL.Path
		ext := filepath.Ext(path)
		if mimeType := mime.TypeByExtension(ext); mimeType != "" {
			w.Header().Set("Content-Type", mimeType)
		}
		http.ServeFile(w, r, path)
	})


	// ===== AUTH GROUP =====
	r.Group(func(r chi.Router) {
		r.Use(db_models.Authenticate)

		r.Get("/products/addWare", func(w http.ResponseWriter, r *http.Request) {
			tmpl := template.Must(template.ParseFiles("html_tmpl/addClothes.html"))
			tmpl.Execute(w, nil)
		})

		r.Post("/products/addReview", func(w http.ResponseWriter, r *http.Request) {
			var review db_models.Review
			if err := json.NewDecoder(r.Body).Decode(&review); err != nil {
				http.Error(w, "Failed to parse data", http.StatusBadRequest)
				return
			}
			_, err := db.Exec("INSERT INTO reviews(clothes_id, author, review) VALUES(?,?,?)",
				review.Clothes_ID, review.Author, review.Review)
			if err != nil {
				http.Error(w, "Failed to add review", http.StatusInternalServerError)
				return
			}
		})

		r.Post("/product/addProduct", func(w http.ResponseWriter, r *http.Request) {
			var p db_models.Clothes
			if err := json.NewDecoder(r.Body).Decode(&p); err != nil {
				http.Error(w, "Ошибка чтения JSON", http.StatusBadRequest)
				return
			}

			res, err := db.Exec("INSERT INTO clothes (name, size, color, description, price) VALUES (?, ?, ?, ?, ?)",
				p.Name, p.Size, p.Color, p.Description, p.Price)
			if err != nil {
				http.Error(w, "Ошибка вставки в clothes", http.StatusInternalServerError)
				return
			}

			clothesID, _ := res.LastInsertId()
			for _, img := range p.Images {
				_, err := db.Exec("INSERT INTO img_sources (clothes_id, src) VALUES (?, ?)", clothesID, img)
				if err != nil {
					http.Error(w, "Ошибка вставки img_sources", http.StatusInternalServerError)
					return
				}
			}

			w.Header().Set("Content-Type", "application/json")
			w.Write([]byte(`{"status":"ok"}`))
		})
	})

	// ===== MAIN PAGE =====
	r.Get("/", func(w http.ResponseWriter, r *http.Request) {
		tmpl := template.Must(template.ParseFiles("index.html"))
		tmpl.Execute(w, nil)
	})

	// ===== PRODUCTS =====
	r.Get("/products/{name}", func(w http.ResponseWriter, r *http.Request) {
		productName := chi.URLParam(r, "name")

	items, err := db_models.GetAllClothesByName(db, productName)
	if err != nil {
		http.Error(w, fmt.Sprintf("Error fetching clothes: %v", err), http.StatusInternalServerError)
		return
	}

		for i := range items {
			rows, err := db.Query("SELECT src FROM img_sources WHERE clothes_id = ?", items[i].ID)
			if err != nil {
				http.Error(w, "Error fetching images", http.StatusInternalServerError)
				return
			}

			var images []string
			for rows.Next() {
				var src string
				rows.Scan(&src)
				images = append(images, src)
			}
			rows.Close()
			items[i].Images = images
		}

		data := db_models.ProductPageData{Title: productName, Items: items}
		tmpl := template.Must(template.ParseFiles("html_tmpl/shop.html"))
		tmpl.Execute(w, data)
	})

		r.Post("/GetProductData", func(w http.ResponseWriter, r *http.Request) {
		var idArr []int

		// Читаем JSON из тела запроса
		if err := json.NewDecoder(r.Body).Decode(&idArr); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}

		// Используем твою функцию из db_models
		results, err := db_models.GetProductData(db, idArr)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		// Отправляем JSON обратно на фронт
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(results)
	})

	// ===== SINGLE PRODUCT WITH REVIEWS =====
	r.Get("/product/{category}/{productID}", func(w http.ResponseWriter, r *http.Request) {
		// category := chi.URLParam(r, "category")
		productID := chi.URLParam(r, "productID")

		id, err := strconv.Atoi(productID)
		if err != nil {
			http.Error(w, "Неверный productID", http.StatusBadRequest)
			return
		}

		item, err := db_models.GetClothesById(db, id)
		if err != nil {
			http.Error(w, "Товар не найден", http.StatusNotFound)
			return
		}

		// картинки
		rows, _ := db.Query("SELECT src FROM img_sources WHERE clothes_id = ?", item.ID)
		var images []string
		for rows.Next() {
			var src string
			rows.Scan(&src)
			images = append(images, src)
		}
		rows.Close()
		item.Images = images

		// отзывы
		reviews, _ := db_models.GetReviewsByClothesID(db, id)
		sources, _ := db_models.GetSomeSources(db, id)

		data := db_models.ProductPageData{
			Title:   item.Name,
			Items:   []db_models.Clothes{*item},
			ImgSources: sources,
			Reviews: reviews,
		}
		log.Println(data)
		tmpl := template.Must(template.ParseFiles("html_tmpl/ware.html"))
		tmpl.Execute(w, data)
	})

	// ===== CART =====
	r.With(db_models.Authenticate).Get("/cart", func(w http.ResponseWriter, r *http.Request) {
		tmpl := template.Must(template.ParseFiles("html_tmpl/cart.html"))
		tmpl.Execute(w, nil)
	})

	// ===== USERS =====
	r.Get("/SignUp", func(w http.ResponseWriter, r *http.Request) {
		tmpl := template.Must(template.ParseFiles("html_tmpl/users/signup.html"))
		tmpl.Execute(w, nil)
	})

	r.Post("/users/signup", func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			http.Error(w, "Ошибка парсинга формы", http.StatusBadRequest)
			return
		}
		username := r.PostForm.Get("username")
		password := r.PostForm.Get("password")
		repeatPassword := r.PostForm.Get("repeat-password")

		if password != repeatPassword {
			http.Error(w, "Пароли не совпадают", http.StatusBadRequest)
			return
		}
		var count int
		_ = db.QueryRow("SELECT COUNT(*) FROM users WHERE name=?", username).Scan(&count)
		if count > 0 {
			http.Error(w, "Пользователь уже существует", http.StatusBadRequest)
			return
		}
		_, err := db.Exec("INSERT INTO users (name, password) VALUES (?, ?)", username, password)
		if err != nil {
			http.Error(w, "Ошибка сохранения", http.StatusInternalServerError)
			return
		}
		http.Redirect(w, r, "/Login", http.StatusSeeOther)
	})

	r.Get("/Login", func(w http.ResponseWriter, r *http.Request) {
		tmpl := template.Must(template.ParseFiles("html_tmpl/users/login.html"))
		tmpl.Execute(w, nil)
	})

	r.Post("/users/Login", func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			http.Error(w, "Ошибка парсинга формы", http.StatusBadRequest)
			return
		}
		username := r.PostForm.Get("username")
		password := r.PostForm.Get("password")

		tokenString, err := db_models.GenerateJWT(username, JWT_utils.JwtKey)
		if err != nil {
			http.Error(w, "Не удалось создать токен", http.StatusInternalServerError)
			return
		}
		http.SetCookie(w, &http.Cookie{
			Name:     "token",
			Value:    tokenString,
			Path:     "/",
			HttpOnly: true,
			Secure:   false,
			SameSite: http.SameSiteLaxMode,
		})

		var dbPassword string
		_ = db.QueryRow(`SELECT password FROM users WHERE name = ?`, username).Scan(&dbPassword)
		if password != dbPassword {
			http.Error(w, "Неверный пароль", http.StatusUnauthorized)
			return
		}
		http.Redirect(w, r, "/", http.StatusSeeOther)
	})

	log.Println("Сервер запущен на http://localhost:5000")
	http.ListenAndServe(":3000", r)
}