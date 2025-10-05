package db_models

type Clothes struct {
    ID          int      `json:"id"`
    Name        string   `json:"name"`
    Size        int      `json:"size"`
    Description string   `json:"description"` 
    Color       string   `json:"color"`
    Price       string   `json: "price"`
    Images      []string `json:"images"`       
}

type Review struct {
	ID        int    `json:"id"`
	Clothes_ID int    `json:"clothes_id"`
	Review    string `json:"review"`
	Author    string `json:"author"`
}

type ImgCloth struct {
    ID        int    `json:"id"`
    ClothesId int `json:"clothes_id"`
    Src       string `json:"src"`
}

type ProductPageData struct {
    Title      string     `json:"title"`
    Items      []Clothes  `json:"items"`
    ImgSources []ImgCloth `json:"img_sources"`
	Reviews []Review `json:"reviews"`
}

type Product struct {
	Category  string `json:"category"`
	ProductID string `json:"product_id"`
	Name      string `json:"name"`
	Price     int    `json:"price"`
}